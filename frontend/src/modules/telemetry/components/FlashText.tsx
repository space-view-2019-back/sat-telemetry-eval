import { useRef, useEffect, useState } from 'react';

interface FlashTextProps {
  value: string;
  title?: string;
  className?: string;
}

/**
 * 数值闪烁组件 - 对齐 Vue FlashText.vue
 * 当 value 发生变化时，短暂高亮背景色后渐隐
 */
const FlashText: React.FC<FlashTextProps> = ({ value, title, className }) => {
  const prevValueRef = useRef(value);
  const [flashing, setFlashing] = useState(false);

  useEffect(() => {
    if (prevValueRef.current !== value) {
      prevValueRef.current = value;
      setFlashing(true);

      const timer = setTimeout(() => {
        setFlashing(false);
      }, 600);

      return () => clearTimeout(timer);
    }
  }, [value]);

  return (
    <span
      className={className}
      title={title || value}
      style={{
        transition: 'background-color 0.6s ease',
        backgroundColor: flashing ? 'rgba(24, 144, 255, 0.15)' : 'transparent',
        borderRadius: 2,
        padding: '0 2px',
      }}
    >
      {value}
    </span>
  );
};

export default FlashText;
