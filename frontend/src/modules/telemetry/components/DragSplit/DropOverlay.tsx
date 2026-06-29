// frontend/src/modules/telemetry/components/DragSplit/DropOverlay.tsx
import React from 'react';
import type { DropPosition } from './types';

interface DropOverlayProps {
  position: DropPosition | null;
  containerRect: DOMRect | null;
}

const DropOverlay: React.FC<DropOverlayProps> = ({ position, containerRect }) => {
  if (!position || position === 'inner' || !containerRect) return null;

  const third = 1 / 3;

  let style: React.CSSProperties = {
    position: 'absolute',
    background: 'rgba(24, 144, 255, 0.15)',
    border: '2px dashed var(--ant-color-primary, #1890ff)',
    borderRadius: 4,
    pointerEvents: 'none',
    zIndex: 100,
    transition: 'all 0.15s ease',
  };

  switch (position) {
    case 'top':
      style = { ...style, top: 0, left: 0, width: '100%', height: `${third * 100}%` };
      break;
    case 'bottom':
      style = { ...style, bottom: 0, left: 0, width: '100%', height: `${third * 100}%` };
      break;
    case 'left':
      style = { ...style, top: 0, left: 0, width: `${third * 100}%`, height: '100%' };
      break;
    case 'right':
      style = { ...style, top: 0, right: 0, width: `${third * 100}%`, height: '100%' };
      break;
  }

  return <div style={style} />;
};

export default DropOverlay;