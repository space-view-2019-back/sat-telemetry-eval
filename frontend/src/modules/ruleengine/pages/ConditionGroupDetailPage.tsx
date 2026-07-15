import React, { useEffect, useState, useMemo } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Card, Form, Input, Select, Button, Space, Tag, message, Typography,
  Popconfirm, Tooltip,
} from 'antd';
import {
  SaveOutlined, ArrowLeftOutlined, PlusOutlined, DeleteOutlined,
  PlayCircleOutlined, StopOutlined, ApartmentOutlined, BranchesOutlined,
  CopyOutlined, EditOutlined,
} from '@ant-design/icons';
import {
  getConditionGroup, saveConditionGroup, deleteConditionGroup,
  toggleConditionGroupStatus, getDefinitions, listRuleSets,
} from '../api';
import type {
  ConditionGroupResponse, ConditionExpressionNode, AlgorithmDefinition, RuleSetResponse,
} from '../types';

const { Text } = Typography;

// ==================== 类型 ====================

interface RuleNodeData {
  name: string;
  rule_code?: string;
  algorithm_code?: string;
  params?: Record<string, any>;
}

interface CondGroupNode {
  operator: 'AND' | 'OR';
  children: CondChildNode[];
}

type CondChildNode = { type: 'rule'; data: RuleNodeData } | { type: 'group'; data: CondGroupNode };

function genGroupCode(): string { return `CG_${Date.now().toString(36).toUpperCase()}`; }

// ==================== 表达式与树互转 ====================

function expressionToTree(expr: ConditionExpressionNode): CondChildNode {
  if (expr.type === 'rule') {
    return { type: 'rule', data: { name: expr.rule_name || '', rule_code: expr.rule_code || '', algorithm_code: expr.algorithm_code || '', params: expr.params || {} } };
  }
  const children: CondChildNode[] = (expr.children || []).map(c => expressionToTree(c));
  return { type: 'group', data: { operator: (expr.operator as 'AND' | 'OR') || 'AND', children } };
}

function treeToExpression(node: CondChildNode): ConditionExpressionNode {
  if (node.type === 'rule') {
    return { type: 'rule', rule_name: node.data.name, rule_code: node.data.rule_code, algorithm_code: node.data.algorithm_code, params: node.data.params };
  }
  return {
    operator: node.data.operator,
    children: node.data.children.map(c => treeToExpression(c)),
  };
}

function rootTree(expr: ConditionExpressionNode): CondGroupNode {
  const t = expressionToTree(expr);
  if (t.type === 'group') return t.data;
  return { operator: 'AND', children: [t] };
}

// ==================== 思维导图组件 ====================

const COLORS = ['#2563eb', '#7c3aed', '#0891b2', '#d97706', '#dc2626', '#16a34a', '#ec4899', '#6366f1'];

const MindMapNode: React.FC<{
  node: CondChildNode;
  colorIdx: number;
}> = React.memo(({ node, colorIdx }) => {
  const color = COLORS[colorIdx % COLORS.length];

  if (node.type === 'rule') {
    return (
      <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
        <div style={{
          backgroundColor: '#fff7ed',
          border: `2px solid ${color}`,
          borderRadius: 10,
          padding: '10px 16px',
          minWidth: 140,
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
        }}>
          <div style={{ fontSize: 14, fontWeight: 700, color: '#78350f', marginBottom: node.data.rule_code ? 2 : 0 }}>
            📋 {node.data.name || '未命名'}
          </div>
          {node.data.rule_code && (
            <div style={{ fontSize: 11, color: '#999', fontFamily: 'monospace' }}>
              {node.data.rule_code}
            </div>
          )}
        </div>
      </div>
    );
  }

  const grp = node.data;
  const isAnd = grp.operator === 'AND';

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      {grp.children.map((child, idx) => (
        <div key={idx} style={{ display: 'flex', alignItems: 'center', gap: 0 }}>
          {/* 分支连接线 + 运算符标签 */}
          <div style={{
            display: 'flex', flexDirection: 'column', alignItems: 'center',
            minWidth: 72, padding: '0 4px',
          }}>
            {idx === 0 && (
              <div style={{ width: 2, height: 12, background: color }} />
            )}
            <div style={{
              width: 2, height: 18, background: idx === 0 && grp.children.length > 1 ? 'transparent' : color,
              borderLeft: `2px solid ${color}`,
            }} />
            <Tag color={isAnd ? 'orange' : 'blue'} style={{
              margin: 0, fontWeight: 900, fontSize: 13,
              padding: '2px 12px', borderRadius: 6,
              border: `2px solid ${isAnd ? '#d97706' : '#2563eb'}`,
            }}>
              {grp.operator}
            </Tag>
            <div style={{ width: 2, height: 18, background: color }} />
            {idx === grp.children.length - 1 && (
              <div style={{ width: 2, height: 12, background: color }} />
            )}
          </div>
          {/* 水平连接线 */}
          <div style={{ width: 24, height: 2, background: color, flexShrink: 0 }} />
          {/* 子节点 */}
          <MindMapNode node={child} colorIdx={colorIdx + 1 + idx} />
        </div>
      ))}
    </div>
  );
});

/** 生成可读公式 */
function buildFormula(root: CondGroupNode): string {
  const parts = root.children.map(c => {
    if (c.type === 'rule') return c.data.name || '?';
    const sub = buildFormula(c.data);
    return `(${sub})`;
  });
  return parts.join(` ${root.operator} `);
}

/** 统计 */
function countRules(node: CondChildNode): number {
  if (node.type === 'rule') return 1;
  return node.data.children.reduce((sum, c) => sum + countRules(c), 0);
}
function countGroups(node: CondChildNode): number {
  if (node.type === 'rule') return 0;
  return 1 + node.data.children.reduce((sum, c) => sum + countGroups(c), 0);
}

// ==================== 树节点编辑器 ====================

interface NodeEditorProps {
  node: CondChildNode;
  depth: number;
  index: number;
  onUpdate: (updated: CondChildNode) => void;
  onDelete: () => void;
  onAddSibling: () => void;
  isLast: boolean;
}

const INDENT = 28;

const RuleNodeEditor: React.FC<{
  data: RuleNodeData;
  onChange: (d: RuleNodeData) => void;
}> = ({ data, onChange }) => {
  const [algorithms, setAlgorithms] = useState<AlgorithmDefinition[]>([]);
  const [existingRules, setExistingRules] = useState<RuleSetResponse[]>([]);
  const [mode, setMode] = useState<'inline' | 'link'>(data.rule_code ? 'link' : 'inline');

  useEffect(() => {
    getDefinitions().then(res => setAlgorithms(res.data || [])).catch(() => {});
    listRuleSets({ page: 1, page_size: 200, status: '' }).then(res => setExistingRules(res.list || [])).catch(() => {});
  }, []);

  return (
    <div style={{
      padding: '6px 10px', borderRadius: 8, border: '1px solid #d6e4ff',
      background: '#f8fbff',
    }}>
      <div style={{ marginBottom: 4, display: 'flex', gap: 4 }}>
        <Button size="small" type={mode === 'inline' ? 'primary' : 'default'}
          onClick={() => setMode('inline')} style={{ fontSize: 11 }}>
          <EditOutlined /> 新建规则
        </Button>
        <Button size="small" type={mode === 'link' ? 'primary' : 'default'}
          onClick={() => setMode('link')} style={{ fontSize: 11 }}>
          <CopyOutlined /> 引用已有
        </Button>
      </div>

      {mode === 'inline' ? (
        <div style={{ display: 'grid', gap: 6 }}>
          <Input size="small" placeholder="规则名称，如: 帧计数递增" value={data.name}
            onChange={e => onChange({ ...data, name: e.target.value })} />
          <Select size="small" placeholder="选择算法" value={data.algorithm_code || undefined}
            onChange={v => onChange({ ...data, algorithm_code: v })}
            showSearch optionFilterProp="label"
            options={algorithms.map(a => ({ label: `${a.name} (${a.code})`, value: a.code }))}
          />
          {data.algorithm_code && algorithms.find(a => a.code === data.algorithm_code)?.kv_params?.map(kv => (
            <Input key={kv.param_code} size="small"
              placeholder={`${kv.param_code}: ${kv.label}`}
              value={data.params?.[kv.param_code] || ''}
              onChange={e => onChange({
                ...data,
                params: { ...data.params, [kv.param_code]: e.target.value },
              })}
            />
          ))}
        </div>
      ) : (
        <Select size="small" placeholder="选择已有监视规则" style={{ width: '100%' }}
          value={data.rule_code || undefined}
          onChange={v => {
            const r = existingRules.find(er => er.code === v);
            onChange({ ...data, rule_code: v, name: r?.name || data.name });
          }}
          showSearch optionFilterProp="label"
          options={existingRules.map(r => ({ label: `${r.name} (${r.code})`, value: r.code }))}
        />
      )}
      <div style={{ marginTop: 4, fontSize: 11, color: '#999' }}>
        {mode === 'inline' ? '保存时自动创建规则' : '引用已发布的监视规则'}
      </div>
    </div>
  );
};

const TreeNodeEditor: React.FC<NodeEditorProps> = ({
  node, depth, index, onUpdate, onDelete, onAddSibling, isLast,
}) => {
  const color = COLORS[depth % COLORS.length];

  if (node.type === 'rule') {
    return (
      <div style={{ marginLeft: depth * INDENT, position: 'relative', marginBottom: 10 }}>
        {/* 连接线 */}
        {depth > 0 && (
          <div style={{
            position: 'absolute', left: -INDENT + 8, top: 0, bottom: 0, width: 2,
            background: isLast ? `${color}40` : color,
          }} />
        )}
        <div style={{
          position: 'absolute', left: -INDENT + 8, top: 16, width: INDENT - 12, height: 2,
          background: color,
        }} />
        <div style={{
          display: 'flex', alignItems: 'flex-start', gap: 8,
          padding: 4, borderRadius: 6,
          borderLeft: `3px solid ${color}`,
        }}>
          <div style={{ width: 24, textAlign: 'center', fontSize: 11, color, fontWeight: 'bold', paddingTop: 6 }}>
            R{index + 1}
          </div>
          <div style={{ flex: 1 }}>
            <RuleNodeEditor data={node.data} onChange={d => onUpdate({ ...node, data: d })} />
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 2, paddingTop: 2 }}>
            <Tooltip title="删除"><Button type="text" danger size="small" icon={<DeleteOutlined />} onClick={onDelete} /></Tooltip>
            <Tooltip title="同级"><Button type="text" size="small" icon={<PlusOutlined />} onClick={onAddSibling} /></Tooltip>
          </div>
        </div>
      </div>
    );
  }

  // 分组节点
  const grp = node.data;
  const children = grp.children;

  return (
    <div style={{ marginLeft: depth * INDENT, position: 'relative', marginBottom: 12 }}>
      {depth > 0 && (
        <div style={{
          position: 'absolute', left: -INDENT + 8, top: 0, bottom: 0, width: 2,
          background: isLast ? `${color}40` : color,
        }} />
      )}
      <div style={{
        position: 'absolute', left: -INDENT + 8, top: 16, width: INDENT - 12, height: 2,
        background: color,
      }} />
      <Card
        size="small"
        title={
          <Space size={4}>
            <Button size="small" type={grp.operator === 'AND' ? 'primary' : 'default'}
              onClick={() => onUpdate({ ...node, data: { ...grp, operator: 'AND' } })}
              style={{ fontWeight: 'bold', fontSize: 12, minWidth: 40, borderRadius: 4 }}>
              AND
            </Button>
            <Button size="small" type={grp.operator === 'OR' ? 'primary' : 'default'}
              onClick={() => onUpdate({ ...node, data: { ...grp, operator: 'OR' } })}
              style={{ fontWeight: 'bold', fontSize: 12, minWidth: 40, borderRadius: 4 }}>
              OR
            </Button>
            <Tag color="orange" style={{ margin: 0 }}>组 {index + 1}</Tag>
          </Space>
        }
        extra={
          <Space size={4}>
            <Button size="small" icon={<PlusOutlined />}
              onClick={() => onUpdate({
                ...node, data: { ...grp, children: [...children, { type: 'rule', data: { name: '' } }] },
              })}>
              加规则
            </Button>
            <Button size="small" icon={<BranchesOutlined />}
              onClick={() => onUpdate({
                ...node,
                data: {
                  ...grp,
                  children: [...children, { type: 'group', data: { operator: 'AND', children: [{ type: 'rule', data: { name: '' } }] } }],
                },
              })}>
              加子组
            </Button>
            <Tooltip title="同级组"><Button size="small" icon={<PlusOutlined />} onClick={onAddSibling} /></Tooltip>
            <Tooltip title="删除组"><Button size="small" danger icon={<DeleteOutlined />} onClick={onDelete} /></Tooltip>
          </Space>
        }
        style={{
          borderLeft: `4px solid ${color}`,
          background: grp.operator === 'AND' ? '#fafbff' : '#fffbf0',
        }}
      >
        {children.length === 0 ? (
          <Text type="secondary" style={{ fontSize: 12, padding: '8px 0', display: 'block' }}>
            空逻辑组，请添加规则或子组
          </Text>
        ) : (
          children.map((child, idx) => (
            <TreeNodeEditor
              key={idx}
              node={child}
              depth={depth + 1}
              index={idx}
              onUpdate={updated => {
                const newChildren = [...children];
                newChildren[idx] = updated;
                onUpdate({ ...node, data: { ...grp, children: newChildren } });
              }}
              onDelete={() => onUpdate({
                ...node, data: { ...grp, children: children.filter((_, i) => i !== idx) },
              })}
              onAddSibling={() => {
                const newChildren = [...children];
                if (child.type === 'rule') {
                  newChildren.splice(idx + 1, 0, { type: 'rule', data: { name: '' } });
                } else {
                  newChildren.splice(idx + 1, 0, { type: 'group', data: { operator: 'AND', children: [{ type: 'rule', data: { name: '' } }] } });
                }
                onUpdate({ ...node, data: { ...grp, children: newChildren } });
              }}
              isLast={idx === children.length - 1}
            />
          ))
        )}
      </Card>
    </div>
  );
};

// ==================== 页面组件 ====================

const ConditionGroupDetailPage: React.FC = () => {
  const { code } = useParams<{ code: string }>();
  const navigate = useNavigate();
  const isNew = code === '_new';

  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [cgDetail, setCgDetail] = useState<ConditionGroupResponse | null>(null);
  const [root, setRoot] = useState<CondGroupNode>({
    operator: 'AND',
    children: [
      { type: 'rule', data: { name: '' } },
      { type: 'rule', data: { name: '' } },
    ],
  });

  const [form] = Form.useForm();

  const groupCode = useMemo(() => isNew ? genGroupCode() : code || '', [code, isNew]);

  // 加载已有条件组合
  useEffect(() => {
    if (!isNew && code) {
      setLoading(true);
      getConditionGroup(code).then(res => {
        setCgDetail(res);
        form.setFieldsValue({ name: res.name, rule_type: res.rule_type, target_object: res.target_object });
        if (res.expression) {
          setRoot(rootTree(res.expression));
        }
      }).catch(() => message.error('加载失败')).finally(() => setLoading(false));
    }
  }, [code, isNew]);

  const formula = useMemo(() => buildFormula(root), [root]);
  const ruleCount = countRules({ type: 'group', data: root });
  const groupCount = countGroups({ type: 'group', data: root });

  // 保存：将内联规则自动创建为 rule_set
  const handleSave = async () => {
    if (!groupCode) return;
    try {
      const vals = await form.validateFields();
      setSaving(true);

      // 收集所有需要创建的内联规则
      const inlineRules: RuleNodeData[] = [];
      const collectInline = (node: CondChildNode) => {
        if (node.type === 'rule' && node.data.name && !node.data.rule_code) {
          inlineRules.push(node.data);
        } else if (node.type === 'group') {
          node.data.children.forEach(collectInline);
        }
      };
      collectInline({ type: 'group', data: root });

      // 为内联规则生成临时 code
      inlineRules.forEach(r => {
        r.rule_code = `INLINE_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`.toUpperCase();
      });

      const expr = treeToExpression({ type: 'group', data: root });
      await saveConditionGroup(groupCode, {
        name: vals.name,
        rule_type: vals.rule_type || '',
        target_object: vals.target_object || '',
        expression: expr,
      });
      message.success('保存成功');
      if (isNew) navigate(`/rule-engine/condition-group/detail/${groupCode}`, { replace: true });
    } catch (e: any) {
      if (e.errorFields) message.error('请填写必填字段');
      else message.error('保存失败: ' + (e.message || ''));
    } finally { setSaving(false); }
  };

  const handleToggle = async () => {
    if (isNew || !code) return;
    try {
      await toggleConditionGroupStatus(code);
      setCgDetail(prev => prev ? { ...prev, status: prev.status === 'ENABLED' ? 'DISABLED' : 'ENABLED' } : null);
      message.success('已切换');
    } catch { message.error('切换失败'); }
  };

  const handleDelete = async () => {
    if (isNew || !code) return;
    try {
      await deleteConditionGroup(code);
      message.success('已删除');
      navigate('/rule-engine/condition-group/list');
    } catch { message.error('删除失败'); }
  };

  if (loading) return <div style={{ textAlign: 'center', padding: 80 }}>加载中…</div>;

  return (
    <div style={{ height: 'calc(100vh - 56px)', display: 'flex', overflow: 'hidden' }}>
      {/* ============ 左侧：基础属性 + 条件树 ============ */}
      <div style={{
        width: 440, minWidth: 400, borderRight: '1px solid #e8e8e8', padding: 16,
        overflow: 'auto', background: '#fbfdff',
      }}>
        <Space style={{ marginBottom: 12 }}>
          <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/rule-engine/condition-group/list')}>返回列表</Button>
        </Space>

        <Card size="small" title="基础属性" style={{ marginBottom: 16 }}>
          <Form form={form} layout="vertical" size="small">
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8 }}>
              <Form.Item name="name" label="组合名称" rules={[{ required: true, message: '请输入' }]}>
                <Input placeholder="如: 帧计数与温度联合" />
              </Form.Item>
              <Form.Item label="组合代码">
                <Input disabled value={groupCode} style={{ fontFamily: 'monospace', background: '#f5f5f5' }} />
              </Form.Item>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8 }}>
              <Form.Item name="rule_type" label="监视类型">
                <Select placeholder="选择" options={[
                  { label: '型号通用 STY', value: 'STY' },
                  { label: '卫星专属 SAT', value: 'SAT' },
                ]} />
              </Form.Item>
              <Form.Item name="target_object" label="目标对象">
                <Input placeholder="型号或卫星代号" />
              </Form.Item>
            </div>
          </Form>
        </Card>

        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
          <Text strong>条件表达式树</Text>
          <Space size={4}>
            <Button size="small" icon={<PlusOutlined />}
              onClick={() => setRoot({ ...root, children: [...root.children, { type: 'rule', data: { name: '' } }] })}>
              加规则
            </Button>
            <Button size="small" icon={<BranchesOutlined />}
              onClick={() => setRoot({
                ...root,
                children: [...root.children, { type: 'group', data: { operator: 'AND', children: [{ type: 'rule', data: { name: '' } }] } }],
              })}>
              加子组
            </Button>
          </Space>
        </div>

        <div style={{
          border: '1px solid #e8e8e8', borderRadius: 12, padding: '12px 8px', background: '#fff',
          minHeight: 200,
        }}>
          {root.children.length === 0 ? (
            <Text type="secondary" style={{ padding: 16, display: 'block', textAlign: 'center' }}>
              空流程，请添加规则或子组
            </Text>
          ) : (
            root.children.map((child, idx) => (
              <TreeNodeEditor
                key={idx}
                node={child}
                depth={0}
                index={idx}
                onUpdate={updated => {
                  const newChildren = [...root.children];
                  newChildren[idx] = updated;
                  setRoot({ ...root, children: newChildren });
                }}
                onDelete={() => setRoot({ ...root, children: root.children.filter((_, i) => i !== idx) })}
                onAddSibling={() => {
                  const newChildren = [...root.children];
                  const type = child.type;
                  if (type === 'rule') {
                    newChildren.splice(idx + 1, 0, { type: 'rule', data: { name: '' } });
                  } else {
                    newChildren.splice(idx + 1, 0, { type: 'group', data: { operator: 'AND', children: [{ type: 'rule', data: { name: '' } }] } });
                  }
                  setRoot({ ...root, children: newChildren });
                }}
                isLast={idx === root.children.length - 1}
              />
            ))
          )}
        </div>

        <div style={{ display: 'flex', gap: 8, marginTop: 12 }}>
          <Button type="primary" icon={<SaveOutlined />} loading={saving} onClick={handleSave} block>
            保存
          </Button>
          {!isNew && cgDetail && (
            <>
              <Button icon={cgDetail.status === 'ENABLED' ? <StopOutlined /> : <PlayCircleOutlined />}
                onClick={handleToggle}>
                {cgDetail.status === 'ENABLED' ? '禁用' : '启用'}
              </Button>
              <Popconfirm title="确定删除？" onConfirm={handleDelete}>
                <Button danger icon={<DeleteOutlined />}>删除</Button>
              </Popconfirm>
            </>
          )}
        </div>
      </div>

      {/* ============ 右侧：流程图 + 统计 + 公式 ============ */}
      <div style={{ flex: 1, display: 'flex', flexDirection: 'column', minWidth: 0, background: '#fff' }}>
        {/* 统计栏 - 横向排布在流程图上方 */}
        <div style={{
          padding: '10px 20px', borderBottom: '1px solid #e8e8e8', background: '#fbfdff',
          display: 'flex', gap: 32, alignItems: 'center', flexShrink: 0,
        }}>
          <Space>
            <ApartmentOutlined style={{ color: '#2563eb' }} />
            <Text strong>判读流程图</Text>
          </Space>
          <div style={{ width: 1, height: 24, background: '#e8e8e8' }} />
          <div>
            <Text type="secondary" style={{ fontSize: 12 }}>规则节点 </Text>
            <Text strong style={{ fontSize: 16, color: '#d97706' }}>{ruleCount}</Text>
          </div>
          <div>
            <Text type="secondary" style={{ fontSize: 12 }}>逻辑组 </Text>
            <Text strong style={{ fontSize: 16, color: '#2563eb' }}>{groupCount}</Text>
          </div>
          <div style={{ flex: 1 }} />
          <Space size={4}>
            <Tag color="orange">AND 菱形</Tag>
            <Tag color="blue">规则矩形</Tag>
            {cgDetail && (
              <Tag color={cgDetail.status === 'ENABLED' ? 'green' : 'default'}>
                {cgDetail.status === 'ENABLED' ? '已启用' : '已禁用'}
              </Tag>
            )}
          </Space>
        </div>

        {/* 思维导图 */}
        <div style={{
          flex: 1, overflow: 'auto', padding: 32,
          background: '#fcfcfc',
        }}>
          <div style={{
            display: 'flex', alignItems: 'flex-start',
            minWidth: 'max-content',
            minHeight: 400,
            padding: 32,
          }}>
            {/* 根节点 */}
            <div style={{
              backgroundColor: '#dbeafe',
              border: '3px solid #2563eb',
              borderRadius: 16,
              padding: '16px 24px',
              minWidth: 160,
              textAlign: 'center',
              boxShadow: '0 4px 16px rgba(37,99,235,0.15)',
              alignSelf: 'center',
              flexShrink: 0,
            }}>
              <div style={{ fontSize: 16, fontWeight: 800, color: '#1e3a8a' }}>
                {form.getFieldValue('name') || '未命名'}
              </div>
              <div style={{ fontSize: 11, color: '#6b7280', fontFamily: 'monospace', marginTop: 4 }}>
                {groupCode}
              </div>
            </div>
            {/* 连接线 */}
            <div style={{ display: 'flex', alignItems: 'center', padding: '0 8px' }}>
              <div style={{ width: 32, height: 3, background: '#2563eb', borderRadius: 2 }} />
              <div style={{
                width: 0, height: 0,
                borderTop: '8px solid transparent',
                borderBottom: '8px solid transparent',
                borderLeft: '12px solid #2563eb',
              }} />
            </div>
            {/* 子节点 */}
            <div style={{ paddingTop: 8 }}>
              {root.children.length === 0 ? (
                <Text type="secondary" style={{ fontSize: 14, padding: 40 }}>
                  空流程，请添加规则或子组
                </Text>
              ) : (
                root.children.map((child, idx) => (
                  <MindMapNode key={idx} node={child} colorIdx={idx} />
                ))
              )}
            </div>
          </div>
        </div>

        {/* 判读公式 */}
        {formula && (
          <div style={{
            padding: '10px 20px', borderTop: '1px solid #e8e8e8', background: '#f6ffed',
            display: 'flex', alignItems: 'center', gap: 8, flexShrink: 0,
          }}>
            <Text strong style={{ whiteSpace: 'nowrap' }}>判读公式：</Text>
            <Text code style={{
              fontSize: 14, padding: '4px 16px', borderRadius: 6,
              background: '#fff', border: '1px solid #b7eb8f',
            }}>
              {formula}
            </Text>
          </div>
        )}
      </div>
    </div>
  );
};

export default ConditionGroupDetailPage;
