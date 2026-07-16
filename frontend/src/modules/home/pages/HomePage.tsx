import React, { useEffect, useState, useMemo } from 'react';
import { useNavigate } from 'umi';
import { message, Avatar, Tooltip } from 'antd';
import {
  UserOutlined,
  RocketOutlined,
  ThunderboltOutlined,
  SettingOutlined,
  EyeOutlined,
  ApiOutlined,
  BellOutlined,
  RightOutlined,
  LogoutOutlined,
  TeamOutlined,
  CloudServerOutlined,
} from '@ant-design/icons';
import { queryUsers } from '@/modules/user/api';
import { fetchAuthedSatellites } from '@/modules/satellite/api';
import { listRuleSets } from '@/modules/ruleengine/api';
import { getMessages } from '@/modules/message-center/api';
import { queryAuditLogs } from '@/modules/audit/api';
import type { AuditLogDTO } from '@/modules/audit/types';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import 'dayjs/locale/zh-cn';
import styles from './HomePage.module.css';

dayjs.extend(relativeTime);
dayjs.locale('zh-cn');

// 辅助：递归统计卫星节点叶子数
function countSatelliteLeaves(nodes: any[]): number {
  let count = 0;
  for (const node of nodes) {
    if (node.children?.length) {
      count += countSatelliteLeaves(node.children);
    } else {
      count += 1;
    }
  }
  return count;
}

// 时间问候
function getGreeting(): string {
  const h = new Date().getHours();
  if (h < 6) return '夜深了';
  if (h < 12) return '早上好';
  if (h < 14) return '中午好';
  if (h < 18) return '下午好';
  return '晚上好';
}

const HomePage: React.FC = () => {
  const navigate = useNavigate();
  const [userInfo, setUserInfo] = useState<any>(null);
  const [stats, setStats] = useState({
    users: 0,
    satellites: 0,
    ruleSets: 0,
    messages: 0,
  });
  const [auditLogs, setAuditLogs] = useState<AuditLogDTO[]>([]);
  const [loading, setLoading] = useState(true);

  const isGuest = userInfo?.role === 'guest';
  const isAdmin = userInfo?.role === 'admin';

  useEffect(() => {
    const token = localStorage.getItem('token');
    if (!token) {
      message.warning('请先登录');
      navigate('/login');
      return;
    }
    const userStr = localStorage.getItem('user');
    if (userStr) {
      try {
        setUserInfo(JSON.parse(userStr));
      } catch {
        // ignore
      }
    }

    // 并行拉取统计数据
    const fetchers: Promise<void>[] = [];

    fetchers.push(
      queryUsers({ page: 1, page_size: 1 })
        .then((res) => setStats((s) => ({ ...s, users: res.total })))
        .catch(() => {}),
    );

    fetchers.push(
      fetchAuthedSatellites()
        .then((res) =>
          setStats((s) => ({ ...s, satellites: countSatelliteLeaves(res || []) })),
        )
        .catch(() => {}),
    );

    fetchers.push(
      listRuleSets({ page: 1, page_size: 1 })
        .then((res) => setStats((s) => ({ ...s, ruleSets: res.total })))
        .catch(() => {}),
    );

    fetchers.push(
      getMessages({ page: 1, page_size: 1 })
        .then((res) => setStats((s) => ({ ...s, messages: res.total })))
        .catch(() => {}),
    );

    fetchers.push(
      queryAuditLogs({ page: 1, pageSize: 8 })
        .then((res) => setAuditLogs(res.items || []))
        .catch(() => {}),
    );

    Promise.allSettled(fetchers).finally(() => setLoading(false));
  }, [navigate]);

  // 格式化日期
  const dateStr = useMemo(
    () =>
      new Date().toLocaleDateString('zh-CN', {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
        weekday: 'long',
      }),
    [],
  );

  // 指标卡片配置
  const metrics = [
    {
      label: '授权卫星',
      value: stats.satellites,
      unit: '颗',
      icon: <RocketOutlined />,
      color: 'oklch(0.55 0.18 155)',
      footnote: '当前可访问',
    },
    {
      label: '规则集',
      value: stats.ruleSets,
      unit: '条',
      icon: <ThunderboltOutlined />,
      color: 'oklch(0.55 0.20 25)',
      footnote: '判读引擎',
    },
    {
      label: '系统消息',
      value: stats.messages,
      unit: '条',
      icon: <BellOutlined />,
      color: 'oklch(0.55 0.15 50)',
      footnote: '累计推送',
    },
    {
      label: '用户',
      value: stats.users,
      unit: '人',
      icon: <TeamOutlined />,
      color: 'oklch(0.55 0.15 280)',
      footnote: '已注册',
    },
  ];

  // 快捷导航
  const navItems = [
    ...(isGuest
      ? []
      : [
          {
            title: 'AIT 多星遥测',
            desc: '实时多星遥测数据流监视',
            path: '/ait-monitor',
            icon: <RocketOutlined />,
            bg: 'oklch(0.95 0.03 155)',
            fg: 'oklch(0.40 0.15 155)',
          },
          {
            title: '遥测帧监视',
            desc: '帧级遥测参数解析与展示',
            path: '/frame-monitor',
            icon: <EyeOutlined />,
            bg: 'oklch(0.95 0.03 25)',
            fg: 'oklch(0.40 0.15 25)',
          },
          {
            title: '判读规则管理',
            desc: '配置与管理自动判读规则',
            path: '/rule-engine/list',
            icon: <ThunderboltOutlined />,
            bg: 'oklch(0.95 0.03 50)',
            fg: 'oklch(0.40 0.12 50)',
          },
          {
            title: '自定义参数',
            desc: '自定义关注参数组合监视',
            path: '/custom-param-monitor',
            icon: <ApiOutlined />,
            bg: 'oklch(0.95 0.03 220)',
            fg: 'oklch(0.40 0.12 220)',
          },
        ]),
    ...(isAdmin
      ? [
          {
            title: '用户管理',
            desc: '系统用户账号与权限管理',
            path: '/user',
            icon: <UserOutlined />,
            bg: 'oklch(0.95 0.03 280)',
            fg: 'oklch(0.40 0.12 280)',
          },
          {
            title: '消息中心',
            desc: '钉钉机器人与推送消息管理',
            path: '/message-center/robots',
            icon: <CloudServerOutlined />,
            bg: 'oklch(0.95 0.03 330)',
            fg: 'oklch(0.40 0.12 330)',
          },
        ]
      : []),
  ];

  // 审计日志动作颜色映射
  const actionColors: Record<string, string> = {
    login: 'oklch(0.60 0.15 155)',
    logout: 'oklch(0.65 0.08 260)',
    create: 'oklch(0.55 0.18 140)',
    update: 'oklch(0.55 0.15 50)',
    delete: 'oklch(0.50 0.20 25)',
  };

  // 审计日志动作标签
  const actionLabels: Record<string, string> = {
    login: '登录',
    logout: '登出',
    create: '创建',
    update: '更新',
    delete: '删除',
    archive: '归档',
    review: '审核',
  };

  return (
    <div className={styles.page}>
      {/* ===== 编辑式头部 ===== */}
      <header className={styles.hero}>
        <div className={styles.heroDate}>{dateStr}</div>
        <h1 className={styles.heroGreeting}>
          {getGreeting()}，
          <span className={styles.heroName}>
            {userInfo?.real_name || userInfo?.username || '用户'}
          </span>
        </h1>
        <div className={styles.heroSub}>卫星遥测数据评估系统</div>
        <div className={styles.heroMeta}>
          <span className={styles.heroMetaItem}>
            <UserOutlined style={{ fontSize: 12 }} />
            {userInfo?.username}
          </span>
          {userInfo?.email && (
            <>
              <span className={styles.heroMetaDot} />
              <span className={styles.heroMetaItem}>{userInfo.email}</span>
            </>
          )}
          {isGuest && (
            <>
              <span className={styles.heroMetaDot} />
              <span className={styles.heroMetaItem}>游客模式</span>
            </>
          )}
        </div>
      </header>

      {/* ===== 核心指标 ===== */}
      <div className={styles.sectionHeader}>
        <span className={styles.sectionTitle}>概览</span>
        <div className={styles.sectionLine} />
      </div>

      <div className={styles.statsGrid}>
        {metrics.map((m) => (
          <div
            key={m.label}
            className={styles.statCard}
            style={{ '--stat-color': m.color } as React.CSSProperties}
          >
            <div className={styles.statLabel}>
              <span className={styles.statIcon}>{m.icon}</span>
              {m.label}
            </div>
            <div className={styles.statValue}>
              {loading ? '—' : m.value.toLocaleString()}
              <span className={styles.statUnit}>{m.unit}</span>
            </div>
            <div className={styles.statFootnote}>{m.footnote}</div>
          </div>
        ))}
      </div>

      {/* ===== 快捷导航 ===== */}
      {navItems.length > 0 && (
        <>
          <div className={styles.sectionHeader}>
            <span className={styles.sectionTitle}>导航</span>
            <div className={styles.sectionLine} />
            <span className={styles.sectionCount}>{navItems.length} 个模块</span>
          </div>

          <div className={styles.navGrid}>
            {navItems.map((item) => (
              <div
                key={item.path}
                className={styles.navCard}
                onClick={() => navigate(item.path)}
              >
                <div
                  className={styles.navCardIcon}
                  style={{
                    '--nav-bg': item.bg,
                    '--nav-color': item.fg,
                  } as React.CSSProperties}
                >
                  {item.icon}
                </div>
                <div className={styles.navCardBody}>
                  <div className={styles.navCardTitle}>{item.title}</div>
                  <div className={styles.navCardDesc}>{item.desc}</div>
                </div>
                <RightOutlined className={styles.navCardArrow} />
              </div>
            ))}
          </div>
        </>
      )}

      {/* ===== 最近活动 ===== */}
      <div className={styles.sectionHeader}>
        <span className={styles.sectionTitle}>动态</span>
        <div className={styles.sectionLine} />
      </div>

      <div className={styles.activityList}>
        {auditLogs.length === 0 ? (
          <div className={styles.activityEmpty}>暂无近期活动记录</div>
        ) : (
          auditLogs.map((log) => (
            <div key={log.id} className={styles.activityItem}>
              <span
                className={styles.activityDot}
                style={{
                  '--dot-color': actionColors[log.action] || 'var(--text-tertiary)',
                } as React.CSSProperties}
              />
              <div className={styles.activityContent}>
                <span className={styles.activityText}>
                  <strong>{log.username}</strong>
                  {' '}
                  {actionLabels[log.action] || log.action}
                  {' '}
                  <span style={{ color: 'var(--text-secondary)' }}>
                    {log.module}
                  </span>
                  {log.resourceName && ` · ${log.resourceName}`}
                </span>
              </div>
              <Tooltip title={dayjs(log.createdAt).format('YYYY-MM-DD HH:mm:ss')}>
                <span className={styles.activityTime}>
                  {dayjs(log.createdAt).fromNow()}
                </span>
              </Tooltip>
            </div>
          ))
        )}
      </div>

      {/* ===== 底部 ===== */}
      <footer className={styles.footer}>
        <span className={styles.footerText}>SAT-TELEMETRY-EVAL</span>
        <div className={styles.footerActions}>
          <Tooltip title="退出登录">
            <button
              onClick={() => {
                localStorage.removeItem('token');
                localStorage.removeItem('user');
                message.success('已退出登录');
                navigate('/login');
              }}
              style={{
                background: 'none',
                border: '1px solid var(--border-thin)',
                borderRadius: 'var(--radius-sm)',
                padding: '4px 12px',
                fontSize: 12,
                color: 'var(--text-tertiary)',
                cursor: 'pointer',
                display: 'flex',
                alignItems: 'center',
                gap: 4,
                transition: 'all 0.2s ease',
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.borderColor = 'var(--accent)';
                e.currentTarget.style.color = 'var(--accent)';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.borderColor = 'var(--border-thin)';
                e.currentTarget.style.color = 'var(--text-tertiary)';
              }}
            >
              <LogoutOutlined />
              退出
            </button>
          </Tooltip>
        </div>
      </footer>
    </div>
  );
};

export default HomePage;
