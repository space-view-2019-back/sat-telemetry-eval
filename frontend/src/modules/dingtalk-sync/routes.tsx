import React, { lazy, Suspense } from 'react';
import { Routes, Route } from 'react-router-dom';
import { Spin } from 'antd';

const DepartmentListPage = lazy(() => import('./pages/DepartmentListPage'));
const SyncLogListPage = lazy(() => import('./pages/SyncLogListPage'));

const DingTalkSyncRoutes: React.FC = () => {
  return (
    <Suspense fallback={<Spin size="large" style={{ display: 'flex', justifyContent: 'center', marginTop: 100 }} />}>
      <Routes>
        <Route path="/departments" element={<DepartmentListPage />} />
        <Route path="/sync-logs" element={<SyncLogListPage />} />
      </Routes>
    </Suspense>
  );
};

export default DingTalkSyncRoutes;
