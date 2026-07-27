import React, { useEffect, useState, useMemo, useCallback, useRef } from 'react';
import { useParams, useNavigate, useLocation } from 'react-router-dom';
import {
  Card, Form, Input, Select, Button, Space, Tag, Tabs, Table, message,
  Descriptions, Modal, Typography, Divider, Spin, Popconfirm, InputNumber, Alert,
} from 'antd';
import {
  SaveOutlined, SendOutlined, ArrowLeftOutlined,
  PlayCircleOutlined, CheckCircleOutlined, EyeOutlined, CopyOutlined, DeleteOutlined,
} from '@ant-design/icons';
import {
  getRuleSetDetail, saveDraft, validateRule, testRule, publishRule,
  listRuleVersions, getDefinitions, applyVersion, deleteRuleVersion,
} from '../api';
import type {
  RuleSetDetailResponse, AlgorithmDefinition, RuleVersionResponse,
  TestRuleResponse, KVParamMapping,
} from '../types';
import { RuleSetStatus } from '../types';

const { TextArea } = Input;
const { Text } = Typography;

// ==================== 监视类型配置 ====================

enum RuleType {
  STY = 'STY',
  SAT = 'SAT',
}

const RULE_TYPE_OPTIONS = [
  { label: '型号通用 (STY)', value: RuleType.STY },
  { label: '卫星专属 (SAT)', value: RuleType.SAT },
];

const MODEL_TYPE_OPTIONS = [
  { label: '东方红五号', value: 'DFH5' },
  { label: '东方红四号', value: 'DFH4' },
  { label: '东方红三号', value: 'DFH3' },
  { label: '实践二十号', value: 'SJ20' },
  { label: '实践二十一号', value: 'SJ21' },
];

const SATELLITE_OPTIONS = [
  { label: '中星16号 (ZX-16)', value: 'ZX16' },
  { label: '中星26号 (ZX-26)', value: 'ZX26' },
  { label: '中星6D (ZX-6D)', value: 'ZX6D' },
  { label: '亚太6D (AP-6D)', value: 'AP6D' },
  { label: '亚太7号 (AP-7)', value: 'AP7' },
];

// ==================== 雪花ID生成器 ====================

class SnowflakeIdGenerator {
  private sequence = 0;
  private lastTimestamp = 0;
  private readonly epoch = 1700000000000;

  next(): string {
    let timestamp = Date.now();
    if (timestamp === this.lastTimestamp) {
      this.sequence = (this.sequence + 1) & 0xfff;
      if (this.sequence === 0) {
        while (timestamp <= this.lastTimestamp) {
          timestamp = Date.now();
        }
      }
    } else {
      this.sequence = 0;
    }
    this.lastTimestamp = timestamp;
    const id = (BigInt(timestamp - this.epoch) << BigInt(22)) | BigInt(this.sequence);
    return id.toString();
  }
}

const snowflake = new SnowflakeIdGenerator();

// ==================== 工具函数 ====================

const isKCode = (code: string) => code.startsWith('K');
const isVCode = (code: string) => code.startsWith('V');
const isRangeCode = (code: string) => code.includes('~');

const getVInputType = (label: string): 'number' | 'string' | 'textarea' => {
  if (/数值|值|下限|上限|阈值|步长|个数|数量|时间|偏移|长度|容差|间隔|增量/i.test(label)) return 'number';
  if (/配置|状态配置|格式/i.test(label)) return 'textarea';
  return 'string';
};

const generateRuleCode = (ruleType: string, algorithmCode: string): string => {
  const id = snowflake.next();
  return `${ruleType}_${algorithmCode}_${id}`.toUpperCase();
};

const buildParameters = (
  kvParams: KVParamMapping[],
  formValues: Record<string, any>,
): Record<string, any> => {
  const params: Record<string, any> = {};
  for (const kv of kvParams) {
    const key = kv.param_code;
    const val = formValues[`kv_${key}`];
    if (val !== undefined && val !== null && val !== '') {
      params[key] = val;
    }
  }
  return params;
};



/** 生成测试记录数组 */
const generateTestRecords = (
  kParams: KVParamMapping[],
  params: Record<string, any>,
  starCode: string,
  baseTime: number,
): string => {
  const recordCount = 20; // 默认生成 20 条测试数据

  if (kParams.length === 0) {
    const records = [];
    for (let i = 0; i < recordCount; i++) {
      records.push({
        starCode,
        paramCode: 'XS001',
        paramValue: String(i + 1),
        gatherTime: new Date((baseTime + i) * 1000).toISOString().replace('T', ' ').substring(0, 19),
      });
    }
    return JSON.stringify(records, null, 2);
  }

  const records: any[] = [];
  for (const kv of kParams) {
    const paramCode = params[kv.param_code] || kv.label || kv.param_code;
    for (let i = 0; i < recordCount; i++) {
      records.push({
        starCode,
        paramCode,
        paramValue: String(i + 1),
        gatherTime: new Date((baseTime + i) * 1000).toISOString().replace('T', ' ').substring(0, 19),
      });
    }
  }
  return JSON.stringify(records, null, 2);
};

/** 从测试数据数组构建 Facts（后端要求 {type, value} 包装格式） */
const buildFactsFromTestData = (testDataArr: any[]): any => {
  const inputs: Record<string, any> = {};
  const series: Record<string, any[]> = {};
  let timestamp = 0;

  for (const item of testDataArr) {
    const { paramCode, paramValue, gatherTime } = item;
    if (!paramCode) continue;
    const val = isNaN(Number(paramValue)) ? paramValue : Number(paramValue);
    const valType = typeof val === 'number' ? 'number' : 'string';
    // 包装为后端 Value 格式 {type, value}
    inputs[paramCode] = { type: valType, value: val };
    if (!series[paramCode]) series[paramCode] = [];
    series[paramCode].push({ type: valType, value: val });
    if (gatherTime) {
      const ts = new Date(gatherTime).getTime();
      if (ts > timestamp) timestamp = ts;
    }
  }

  return { inputs, series, timestamp };
};

// ==================== 页面组件 ====================

const RuleSetDetailPage: React.FC = () => {
  const { code } = useParams<{ code: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const isNew = code === '_new';
  const initialTab = location.hash === '#versions' ? 'versions' : 'basic';

  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [detail, setDetail] = useState<RuleSetDetailResponse | null>(null);
  const [algorithms, setAlgorithms] = useState<AlgorithmDefinition[]>([]);
  const [algorithmsLoaded, setAlgorithmsLoaded] = useState(false);
  const [versions, setVersions] = useState<RuleVersionResponse[]>([]);
  const [versionsTotal, setVersionsTotal] = useState(0);
  const [testModalVisible, setTestModalVisible] = useState(false);
  const [testResult, setTestResult] = useState<TestRuleResponse | null>(null);
  const [testDataJson, setTestDataJson] = useState('[]');
  const [testVersionDef, setTestVersionDef] = useState<any>(null); // 当前测试的版本定义
  const [selectedAlgorithm, setSelectedAlgorithm] = useState<AlgorithmDefinition | null>(null);
  const [activeTab, setActiveTab] = useState(initialTab);
  const [useRawJson, setUseRawJson] = useState(false);
  const [ruleType, setRuleType] = useState<RuleType | null>(null);
  const [versionDetailVisible, setVersionDetailVisible] = useState(false);
  const [selectedVersion, setSelectedVersion] = useState<RuleVersionResponse | null>(null);
  const nameManuallyChanged = useRef(false);
  const isAutoUpdatingName = useRef(false);

  const [form] = Form.useForm();

  // 加载算法定义
  useEffect(() => {
    getDefinitions().then((res) => {
      setAlgorithms(res.data || []);
      setAlgorithmsLoaded(true);
    }).catch(() => setAlgorithmsLoaded(true));
  }, []);

  // 加载规则集详情（编辑模式）- 等算法加载完成后再加载
  useEffect(() => {
    if (!isNew && code && algorithmsLoaded) {
      setLoading(true);
      getRuleSetDetail(code)
        .then((res) => {
          setDetail(res);
          const algo = algorithms.find((a) => a.code === res.algorithm_code);
          setSelectedAlgorithm(algo || null);

          const codePrefix = res.rule_type || res.code?.split('_')[0];
          if (codePrefix === RuleType.STY || codePrefix === RuleType.SAT) {
            setRuleType(codePrefix as RuleType);
          }

          if (algo?.kv_params && algo.kv_params.length > 0 && res.definition) {
            const def = res.definition.parameters || res.definition;
            const kvValues: Record<string, any> = {};
            for (const kv of algo.kv_params) {
              if (def[kv.param_code] !== undefined) {
                kvValues[`kv_${kv.param_code}`] = def[kv.param_code];
              }
            }
            form.setFieldsValue({
              code: res.code,
              name: res.name,
              algorithm_code: res.algorithm_code,
              rule_type: codePrefix,
              target_object: res.target_object,
              consecutive_count: res.consecutive_count || 1,
              ...kvValues,
            });
          } else {
            form.setFieldsValue({
              code: res.code,
              name: res.name,
              algorithm_code: res.algorithm_code,
              rule_type: codePrefix,
              target_object: res.target_object,
              consecutive_count: res.consecutive_count || 1,
              definition: res.definition ? JSON.stringify(res.definition, null, 2) : '{}',
            });
            if (algo && (!algo.kv_params || algo.kv_params.length === 0)) {
              setUseRawJson(true);
            }
          }
        })
        .catch(() => message.error('加载监视详情失败'))
        .finally(() => setLoading(false));
    }
  }, [code, isNew, algorithmsLoaded, algorithms]);

  // 加载版本历史
  const loadVersions = async () => {
    if (!code || isNew) return;
    try {
      const res = await listRuleVersions(code, { page: 1, page_size: 50 });
      setVersions(res.list || []);
      setVersionsTotal(res.total || 0);
    } catch (error) {
      // ignore
    }
  };

  useEffect(() => {
    loadVersions();
  }, [code, isNew]);

  const formValues = Form.useWatch([], form);

  // 监听K/V参数变化，自动更新监视名称 = K参数_算法名称(V设定值)
  useEffect(() => {
    if (!selectedAlgorithm || nameManuallyChanged.current || isAutoUpdatingName.current) return;

    const kParams = selectedAlgorithm.kv_params?.filter(kv => isKCode(kv.param_code)) || [];
    const vParams = selectedAlgorithm.kv_params?.filter(kv => isVCode(kv.param_code)) || [];
    if (kParams.length === 0 && vParams.length === 0) return;

    const kValues = kParams.map(kv => {
      const val = formValues?.[`kv_${kv.param_code}`];
      return (val !== undefined && val !== null && String(val).trim() !== '')
        ? String(val).trim()
        : kv.param_code;
    });

    const vValues = vParams.map(kv => {
      const val = formValues?.[`kv_${kv.param_code}`];
      return (val !== undefined && val !== null && String(val).trim() !== '')
        ? String(val).trim()
        : kv.param_code;
    });

    const kPart = kValues.length > 0 ? `${kValues.join('_')}_` : '';
    const vPart = vValues.length > 0 ? `(${vValues.join('-')})` : '';
    const generatedName = `${kPart}${selectedAlgorithm.name}${vPart}`;
    const currentName = form.getFieldValue('name');

    if (currentName !== generatedName) {
      isAutoUpdatingName.current = true;
      form.setFieldsValue({ name: generatedName });
      Promise.resolve().then(() => { isAutoUpdatingName.current = false; });
    }
  }, [formValues, selectedAlgorithm]);

  const handleRuleTypeChange = useCallback((val: RuleType) => {
    setRuleType(val);
    form.setFieldsValue({ target_object: undefined });
    const algoCode = form.getFieldValue('algorithm_code');
    if (algoCode) {
      form.setFieldsValue({ code: generateRuleCode(val, algoCode) });
    }
  }, [form]);

  const handleAlgorithmChange = useCallback((algoCode: string) => {
    const algo = algorithms.find((a) => a.code === algoCode);
    setSelectedAlgorithm(algo || null);
    setUseRawJson(!algo?.kv_params || algo.kv_params.length === 0);
    nameManuallyChanged.current = false;

    const fieldsToReset: Record<string, any> = {};
    if (selectedAlgorithm?.kv_params) {
      for (const kv of selectedAlgorithm.kv_params) {
        fieldsToReset[`kv_${kv.param_code}`] = undefined;
      }
    }
    const currentRuleType = form.getFieldValue('rule_type') || ruleType;
    if (currentRuleType && algoCode) {
      fieldsToReset.code = generateRuleCode(currentRuleType, algoCode);
    }
    if (algo) {
      const kCodes = algo.kv_params?.filter(kv => isKCode(kv.param_code)).map(kv => kv.param_code) || [];
      const vCodes = algo.kv_params?.filter(kv => isVCode(kv.param_code)).map(kv => kv.param_code) || [];
      const kPart = kCodes.length > 0 ? `${kCodes.join('_')}_` : '';
      const vPart = vCodes.length > 0 ? `(${vCodes.join('-')})` : '';
      fieldsToReset.name = `${kPart}${algo.name}${vPart}`;
    }
    form.setFieldsValue(fieldsToReset);
  }, [algorithms, selectedAlgorithm, form, ruleType]);

  const generatedJson = useMemo(() => {
    if (!selectedAlgorithm?.kv_params || selectedAlgorithm.kv_params.length === 0) return null;
    try {
      const params = buildParameters(selectedAlgorithm.kv_params, formValues || {});
      return { algorithm_code: selectedAlgorithm.code, parameters: params };
    } catch { return null; }
  }, [selectedAlgorithm, formValues]);

  const handleSave = async () => {
    try {
      const values = await form.validateFields();
      setSaving(true);
      let definitionObj: any;
      if (useRawJson) {
        definitionObj = JSON.parse(values.definition);
      } else {
        definitionObj = generatedJson || {};
      }
      await saveDraft(values.code, {
        definition: {
          code: values.code,
          name: values.name,
          algorithm_code: values.algorithm_code,
          parameters: definitionObj.parameters || definitionObj,
        },
        rule_type: values.rule_type,
        target_object: values.target_object,
        name: values.name,
        consecutive_count: values.consecutive_count || 1,
      });
      message.success('草稿保存成功');
      if (isNew) {
        navigate(`/rule-engine/detail/${values.code}`, { replace: true });
      } else {
        loadVersions();
      }
    } catch (error: any) {
      if (error.errorFields) message.error('请检查表单');
      else message.error('保存失败: ' + (error.message || '未知错误'));
    } finally {
      setSaving(false);
    }
  };

  const handleValidate = async () => {
    try {
      const values = await form.validateFields();
      let definitionObj: any;
      if (useRawJson) definitionObj = JSON.parse(values.definition);
      else definitionObj = generatedJson || {};
      const result = await validateRule(values.code, {
        code: values.code,
        name: values.name,
        algorithm_code: values.algorithm_code,
        parameters: definitionObj.parameters || definitionObj,
      });
      if (result.valid) message.success('监视校验通过');
      else Modal.error({ title: '监视校验失败', content: result.errors?.join('\n') || '未知错误' });
    } catch (error: any) {
      message.error('校验失败: ' + (error.message || '未知错误'));
    }
  };

  const handlePublish = async () => {
    if (!code || isNew) return;
    try {
      await publishRule(code);
      message.success('监视发布成功');
      const res = await getRuleSetDetail(code);
      setDetail(res);
      loadVersions();
    } catch (error) {
      message.error('发布失败');
    }
  };

  // 测试规则 - 使用指定版本的定义
  const handleTest = async () => {
    try {
      if (!testVersionDef) {
        message.error('未找到测试版本的定义');
        return;
      }
      const testDataArr = JSON.parse(testDataJson);
      if (!Array.isArray(testDataArr)) {
        message.error('测试数据必须是数组格式');
        return;
      }
      const facts = buildFactsFromTestData(testDataArr);
      const result = await testRule(code!, {
        definition: testVersionDef,
        test_data: facts,
      });
      setTestResult(result);
    } catch (error: any) {
      message.error('测试失败: ' + (error.message || '未知错误'));
    }
  };

  // 打开版本测试弹窗
  const handleVersionTest = (record: RuleVersionResponse) => {
    const def = typeof record.definition === 'string' ? JSON.parse(record.definition) : record.definition;
    setTestVersionDef(def);
    // 根据版本定义中的参数生成测试模板
    const targetObj = form.getFieldValue('target_object') || '';
    const params = def?.parameters || {};
    const now = Math.floor(Date.now() / 1000);
    const starCode = targetObj || 'SAT001';
    // 提取 K 参数的实际值
    const kParamCodes: KVParamMapping[] = [];
    if (selectedAlgorithm?.kv_params) {
      for (const kv of selectedAlgorithm.kv_params) {
        if (isKCode(kv.param_code)) {
          kParamCodes.push(kv);
        }
      }
    }
    setTestDataJson(generateTestRecords(kParamCodes, params, starCode, now));
    setTestResult(null);
    setTestModalVisible(true);
  };

  // 查看版本详情
  const handleViewVersion = (record: RuleVersionResponse) => {
    setSelectedVersion(record);
    setVersionDetailVisible(true);
  };

  // 应用版本：切换当前版本并启用规则
  const handleApplyVersion = async (record: RuleVersionResponse) => {
    if (!code || isNew) return;
    try {
      await applyVersion(code, record.version);
      message.success(`已应用版本 v${record.version}`);
      const res = await getRuleSetDetail(code);
      setDetail(res);
      loadVersions();
    } catch (error: any) {
      message.error('应用版本失败: ' + (error.message || '未知错误'));
    }
  };

  // 删除版本（仅草稿状态）
  const handleDeleteVersion = async (record: RuleVersionResponse) => {
    if (!code || isNew) return;
    try {
      await deleteRuleVersion(code, record.version);
      message.success(`版本 v${record.version} 已删除`);
      loadVersions();
    } catch (error: any) {
      message.error('删除版本失败: ' + (error.message || '未知错误'));
    }
  };

  // 算法选项（按分类分组）
  const algorithmOptions = useMemo(() => {
    const groups: Record<string, AlgorithmDefinition[]> = {};
    for (const a of algorithms) {
      if (!groups[a.category]) groups[a.category] = [];
      groups[a.category].push(a);
    }
    return Object.entries(groups).map(([category, items]) => ({
      label: category,
      options: items.map((a) => ({ label: `${a.name} (${a.code})`, value: a.code })),
    }));
  }, [algorithms]);

  const targetObjectOptions = useMemo(() => {
    if (ruleType === RuleType.STY) return MODEL_TYPE_OPTIONS;
    if (ruleType === RuleType.SAT) return SATELLITE_OPTIONS;
    return [];
  }, [ruleType]);

  // K 参数列表（用于测试数据生成）
  const kParams = useMemo(() => {
    return selectedAlgorithm?.kv_params?.filter((kv) => isKCode(kv.param_code)) || [];
  }, [selectedAlgorithm]);

  // 版本历史表格列
  const versionColumns = [
    { title: '版本', dataIndex: 'version', width: 80, render: (v: number) => `v${v}` },
    {
      title: '状态', dataIndex: 'status', width: 100,
      render: (status: string) => {
        const colorMap: Record<string, string> = { DRAFT: 'default', VALIDATED: 'processing', PUBLISHED: 'success', ARCHIVED: 'warning' };
        const textMap: Record<string, string> = { DRAFT: '草稿', VALIDATED: '已校验', PUBLISHED: '已发布', ARCHIVED: '已归档' };
        return <Tag color={colorMap[status] || 'default'}>{textMap[status] || status}</Tag>;
      },
    },
    { title: '创建者', dataIndex: 'created_by', width: 100 },
    { title: '创建时间', dataIndex: 'created_at', width: 180, render: (v: number) => v ? new Date(v * 1000).toLocaleString() : '-' },
    {
      title: '操作', width: 320,
      render: (_: any, record: RuleVersionResponse) => (
        <Space>
          <a onClick={() => handleVersionTest(record)}><PlayCircleOutlined /> 测试</a>
          <a onClick={() => handleViewVersion(record)}><EyeOutlined /> 详情</a>
          {record.status !== 'PUBLISHED' && (
            <Popconfirm title={`确定应用版本 v${record.version}？应用后将启用该版本。`} onConfirm={() => handleApplyVersion(record)}>
              <a style={{ color: '#1677ff' }}><CopyOutlined /> 应用</a>
            </Popconfirm>
          )}
          {record.status === 'DRAFT' && (
            <Popconfirm title={`确定删除草稿版本 v${record.version}？`} onConfirm={() => handleDeleteVersion(record)}>
              <a style={{ color: '#ff4d4f' }}><DeleteOutlined /> 删除</a>
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ];

  // 渲染 KV 参数表单
  const renderKVParamForm = () => {
    if (!selectedAlgorithm?.kv_params || selectedAlgorithm.kv_params.length === 0) return null;
    const kItems = selectedAlgorithm.kv_params.filter((kv) => isKCode(kv.param_code));
    const vItems = selectedAlgorithm.kv_params.filter((kv) => isVCode(kv.param_code));
    return (
      <div>
        {kItems.length > 0 && (
          <>
            <Divider orientation="left" plain><Text type="secondary">参数代号配置（K 字段 - 运行时读取参数值）</Text></Divider>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(300px, 1fr))', gap: 12 }}>
              {kItems.map((kv) => (
                <Form.Item key={kv.param_code} name={`kv_${kv.param_code}`}
                  label={<><Tag color="blue">{kv.param_code}</Tag> {kv.label}</>}
                  rules={kv.required ? [{ required: true, message: `请输入 ${kv.label}` }] : []}
                  tooltip="输入参数代号，如 XS0003、ZB0011 等">
                  <Input placeholder="例如: XS0003" />
                </Form.Item>
              ))}
            </div>
          </>
        )}
        {vItems.length > 0 && (
          <>
            <Divider orientation="left" plain><Text type="secondary">固定配置属性（V 字段 - 编译时确定的常量）</Text></Divider>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(300px, 1fr))', gap: 12 }}>
              {vItems.map((kv) => {
                if (isRangeCode(kv.param_code)) {
                  return (
                    <Form.Item key={kv.param_code} name={`kv_${kv.param_code}`}
                      label={<><Tag color="green">{kv.param_code}</Tag> {kv.label}</>}
                      rules={kv.required ? [{ required: true, message: `请输入 ${kv.label}` }] : []}>
                      <TextArea rows={2} placeholder="例如: 0,1.2/状态1,1.2,2.4/状态2" />
                    </Form.Item>
                  );
                }
                const inputType = getVInputType(kv.label);
                return (
                  <Form.Item key={kv.param_code} name={`kv_${kv.param_code}`}
                    label={<><Tag color="green">{kv.param_code}</Tag> {kv.label}</>}
                    rules={kv.required ? [{ required: true, message: `请输入 ${kv.label}` }] : []}>
                    {inputType === 'number' ? <InputNumber style={{ width: '100%' }} placeholder={`输入${kv.label}`} /> : <Input placeholder={`输入${kv.label}`} />}
                  </Form.Item>
                );
              })}
            </div>
          </>
        )}
        {selectedAlgorithm.outputFormat && (
          <>
            <Divider orientation="left" plain><Text type="secondary">输出信息格式</Text></Divider>
            <Descriptions column={1} size="small" bordered style={{ marginBottom: 16 }}>
              <Descriptions.Item label="成功输出"><Text code>{selectedAlgorithm.outputFormat.success || '无信息'}</Text></Descriptions.Item>
              <Descriptions.Item label="失败输出"><Text code>{selectedAlgorithm.outputFormat.failure}</Text></Descriptions.Item>
            </Descriptions>
          </>
        )}
        <Divider orientation="left" plain><Text type="secondary">自动生成的监视 JSON（预览）</Text></Divider>
        <pre style={{ background: '#f6f8fa', padding: 16, borderRadius: 8, border: '1px solid #d0d7de', fontSize: 13, fontFamily: 'monospace', maxHeight: 300, overflow: 'auto' }}>
          {generatedJson ? JSON.stringify(generatedJson, null, 2) : '{}'}
        </pre>
      </div>
    );
  };

  if (loading) {
    return <Spin size="large" style={{ display: 'block', margin: '100px auto' }} />;
  }

  return (
    <div style={{ padding: 24 }}>
      <Card
        title={
          <Space>
            <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/rule-engine/list')}>返回</Button>
            <span>{isNew ? '新建监视' : `编辑监视: ${detail?.code}`}</span>
          </Space>
        }
        extra={
          <Space>
            {activeTab === 'basic' && (
              <>
                <Button icon={<SaveOutlined />} loading={saving} onClick={handleSave}>保存草稿</Button>
                <Button icon={<CheckCircleOutlined />} onClick={handleValidate}>校验</Button>
                {!isNew && detail?.status === RuleSetStatus.Disabled && detail?.current_version > 0 && (
                  <Button type="primary" icon={<SendOutlined />} onClick={handlePublish}>发布</Button>
                )}
              </>
            )}
          </Space>
        }
      >
        <Tabs activeKey={activeTab} onChange={(key) => setActiveTab(key)} items={[
          {
            key: 'basic', label: '基本信息',
            children: (
              <Form form={form} layout="vertical">
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
                  <Form.Item name="rule_type" label="监视类型" rules={[{ required: true, message: '请选择监视类型' }]}>
                    <Select options={RULE_TYPE_OPTIONS} placeholder="选择监视类型" onChange={handleRuleTypeChange} />
                  </Form.Item>
                  <Form.Item name="target_object"
                    label={ruleType === RuleType.STY ? '型号选择' : ruleType === RuleType.SAT ? '卫星选择' : '目标对象'}
                    rules={ruleType ? [{ required: true, message: '请选择目标对象' }] : []}>
                    <Select options={targetObjectOptions}
                      placeholder={ruleType === RuleType.STY ? '选择型号' : ruleType === RuleType.SAT ? '选择卫星' : '请先选择监视类型'}
                      showSearch optionFilterProp="label" disabled={!ruleType} />
                  </Form.Item>
                </div>
                <Form.Item name="algorithm_code" label="算法类型" rules={[{ required: true, message: '请选择算法类型' }]}>
                  <Select options={algorithmOptions} placeholder="选择算法" showSearch optionFilterProp="label" onChange={handleAlgorithmChange} />
                </Form.Item>
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
                  <Form.Item name="consecutive_count" label="连续判读次数" tooltip="连续满足条件的次数，默认为1次" initialValue={1}>
                    <InputNumber min={1} max={100} style={{ width: '100%' }} placeholder="1" />
                  </Form.Item>
                </div>
                <Form.Item name="code" label="监视代码" tooltip="自动生成：监视类型_算法编码_雪花ID">
                  <Input disabled placeholder="选择算法类型和监视类型后自动生成"
                    style={{ fontFamily: 'monospace', color: '#333', backgroundColor: '#f5f5f5' }} />
                </Form.Item>
                <Form.Item name="name" label="监视名称" rules={[{ required: true, message: '请输入监视名称' }]}>
                  <Input placeholder="默认为关联参数+算法名称，可自定义修改" onChange={() => { nameManuallyChanged.current = true; }} />
                </Form.Item>
                {selectedAlgorithm && !useRawJson ? renderKVParamForm() : (
                  <>
                    {selectedAlgorithm && <Alert type="info" message="该算法参数结构不统一，请手动输入 JSON" style={{ marginBottom: 16 }} showIcon />}
                    <Form.Item name="definition" label="监视定义 (JSON)"
                      rules={[{ required: true, message: '请输入监视定义' }, { validator: (_, v) => { try { JSON.parse(v); return Promise.resolve(); } catch { return Promise.reject('JSON格式无效'); } } }]}>
                      <TextArea rows={12} placeholder='{"parameters": {...}}' style={{ fontFamily: 'monospace' }} />
                    </Form.Item>
                  </>
                )}
              </Form>
            ),
          },
          ...(!isNew ? [
            {
              key: 'versions', label: `版本历史 (${versionsTotal})`,
              children: <Table dataSource={versions} columns={versionColumns} rowKey="id" size="small" pagination={false} />,
            },
            {
              key: 'js', label: '生成的JavaScript',
              children: <pre style={{ background: '#f5f5f5', padding: 16, borderRadius: 8, overflow: 'auto' }}>{detail?.generated_js || '// 未生成'}</pre>,
            },
          ] : []),
        ]} />
      </Card>

      {/* 版本详情弹窗 */}
      <Modal
        title={`版本 v${selectedVersion?.version || ''} 配置详情`}
        open={versionDetailVisible}
        onCancel={() => { setVersionDetailVisible(false); setSelectedVersion(null); }}
        footer={[
          selectedVersion?.status !== 'PUBLISHED' && (
            <Button key="apply" type="primary" onClick={() => { if (selectedVersion) { handleApplyVersion(selectedVersion); setVersionDetailVisible(false); } }}>
              应用此版本
            </Button>
          ),
          <Button key="close" onClick={() => { setVersionDetailVisible(false); setSelectedVersion(null); }}>关闭</Button>,
        ]}
        width={700}
      >
        {selectedVersion && (
          <div>
            <Descriptions column={2} size="small" bordered style={{ marginBottom: 16 }}>
              <Descriptions.Item label="版本号">v{selectedVersion.version}</Descriptions.Item>
              <Descriptions.Item label="状态">
                <Tag color={selectedVersion.status === 'PUBLISHED' ? 'success' : selectedVersion.status === 'DRAFT' ? 'default' : 'processing'}>
                  {selectedVersion.status}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label="创建者">{selectedVersion.created_by}</Descriptions.Item>
              <Descriptions.Item label="创建时间">{selectedVersion.created_at ? new Date(selectedVersion.created_at * 1000).toLocaleString() : '-'}</Descriptions.Item>
              <Descriptions.Item label="校验和" span={2}><Text code>{selectedVersion.checksum}</Text></Descriptions.Item>
            </Descriptions>
            <Divider orientation="left" plain>监视定义</Divider>
            <pre style={{ background: '#f6f8fa', padding: 16, borderRadius: 8, border: '1px solid #d0d7de', fontSize: 13, fontFamily: 'monospace', maxHeight: 400, overflow: 'auto' }}>
              {typeof selectedVersion.definition === 'string' ? selectedVersion.definition : JSON.stringify(selectedVersion.definition, null, 2)}
            </pre>
            {selectedVersion.generated_js && (
              <>
                <Divider orientation="left" plain>生成的 JavaScript</Divider>
                <pre style={{ background: '#f5f5f5', padding: 16, borderRadius: 8, fontSize: 12, fontFamily: 'monospace', maxHeight: 200, overflow: 'auto' }}>
                  {selectedVersion.generated_js}
                </pre>
              </>
            )}
          </div>
        )}
      </Modal>

      {/* 测试弹窗 */}
      <Modal
        title="测试监视"
        open={testModalVisible}
        onCancel={() => { setTestModalVisible(false); setTestResult(null); }}
        onOk={handleTest}
        okText="执行测试"
        width={800}
      >
        <div style={{ marginBottom: 16 }}>
          <Alert
            type="info"
            showIcon
            style={{ marginBottom: 12 }}
            message="测试数据格式说明"
            description={
              <div>
                <p>输入数组格式，每条记录包含：</p>
                <ul>
                  <li><Text code>starCode</Text> - 卫星代号</li>
                  <li><Text code>paramCode</Text> - 参数代号（对应算法的 K01、K02 等字段）</li>
                  <li><Text code>paramValue</Text> - 参数值</li>
                  <li><Text code>gatherTime</Text> - 参数采集时间（格式: YYYY-MM-DD HH:mm:ss）</li>
                </ul>
                {kParams.length > 0 && (
                  <p style={{ marginTop: 8 }}>
                    当前算法的 K 参数：<Space>{kParams.map((kv) => <Tag key={kv.param_code} color="blue">{kv.param_code}: {kv.label}</Tag>)}</Space>
                  </p>
                )}
              </div>
            }
          />
          <div style={{ marginBottom: 8 }}>
            <Space>
              <Text strong>测试数据 (JSON 数组):</Text>
              <Button size="small" onClick={() => {
                const targetObj = form.getFieldValue('target_object') || '';
                const params = testVersionDef?.parameters || {};
                const baseTime = Math.floor(Date.now() / 1000);
                setTestDataJson(generateTestRecords(kParams, params, targetObj, baseTime));
              }}>重新生成模板</Button>
            </Space>
          </div>
          <TextArea
            value={testDataJson}
            onChange={(e) => setTestDataJson(e.target.value)}
            rows={12}
            style={{ fontFamily: 'monospace', fontSize: 12 }}
          />
        </div>
        {testResult && (
          <Card size="small" title="测试结果">
            <Descriptions column={1} size="small">
              <Descriptions.Item label="匹配">
                <Tag color={testResult.result.matched ? 'green' : 'default'}>{testResult.result.matched ? '是' : '否'}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label="代码">{testResult.result.code}</Descriptions.Item>
              <Descriptions.Item label="消息">{testResult.result.message}</Descriptions.Item>
            </Descriptions>
            
          </Card>
        )}
      </Modal>
    </div>
  );
};

export default RuleSetDetailPage;
