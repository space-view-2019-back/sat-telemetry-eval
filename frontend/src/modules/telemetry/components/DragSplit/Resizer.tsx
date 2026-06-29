// frontend/src/modules/telemetry/components/DragSplit/Resizer.tsx
import React, { useCallback, useRef } from 'react';

interface ResizerProps {
  direction: 'horizontal' | 'vertical';
  onResize: (deltaPercent: number) => void;
}

const Resizer: React.FC<ResizerProps> = ({ direction, onResize }) => {
  const startRef = useRef<{ x: number; y: number }>({ x: 0, y: 0 });
  const isDraggingRef = useRef(false);

  const handleMouseDown = useCallback(
    (e: React.MouseEvent) => {
      e.preventDefault();
      isDraggingRef.current = true;
      startRef.current = { x: e.clientX, y: e.clientY };

      const handleMouseMove = (ev: MouseEvent) => {
        if (!isDraggingRef.current) return;
        const deltaX = ev.clientX - startRef.current.x;
        const deltaY = ev.clientY - startRef.current.y;
        const parent = (e.target as HTMLElement).parentElement;
        if (!parent) return;
        const parentSize =
          direction === 'horizontal' ? parent.clientWidth : parent.clientHeight;
        const delta = direction === 'horizontal' ? deltaX : deltaY;
        const deltaPercent = (delta / parentSize) * 100;
        onResize(deltaPercent);
        startRef.current = { x: ev.clientX, y: ev.clientY };
      };

      const handleMouseUp = () => {
        isDraggingRef.current = false;
        document.removeEventListener('mousemove', handleMouseMove);
        document.removeEventListener('mouseup', handleMouseUp);
      };

      document.addEventListener('mousemove', handleMouseMove);
      document.addEventListener('mouseup', handleMouseUp);
    },
    [direction, onResize],
  );

  const isHorizontal = direction === 'horizontal';

  return (
    <div
      onMouseDown={handleMouseDown}
      style={{
        flexShrink: 0,
        background: 'transparent',
        border: '1px solid transparent',
        cursor: isHorizontal ? 'col-resize' : 'row-resize',
        width: isHorizontal ? 4 : '100%',
        height: isHorizontal ? '100%' : 4,
      }}
    />
  );
};

export default Resizer;