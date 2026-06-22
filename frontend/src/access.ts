// access.ts - 权限控制

import { useAuthStore } from '@/modules/auth/store';

export default function access(initialState: any) {
  const { user } = useAuthStore();
  const role = user?.role;

  return {
    // 文档管理权限
    canCreateDocument: role === 'admin' || role === 'user',
    canEditDocument: role === 'admin' || role === 'user',
    canDeleteDocument: role === 'admin',
    canArchiveDocument: role === 'admin',
    canGenerateDocument: role === 'admin' || role === 'user',

    // 审核权限
    canReviewDocument: role === 'admin' || role === 'reviewer',

    // 用户管理权限
    canManageUsers: role === 'admin',

    // 系统管理权限
    canViewAuditLogs: role === 'admin',
    canManageSystem: role === 'admin',

    // 游客标识（用于UI展示和菜单过滤）
    isGuest: role === 'guest',

    // 是否已登录（任意角色）
    isLoggedIn: !!role,
  };
}
