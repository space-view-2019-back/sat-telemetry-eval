// frontend/src/modules/telemetry/components/DragSplit/constants.ts

export const MIN_RATIO = 20;
export const MAX_RATIO = 80;

export const DIRECTION = {
  HORIZONTAL: 'horizontal',
  VERTICAL: 'vertical',
} as const;

export const DROP_POSITION = {
  INNER: 'inner',
  TOP: 'top',
  BOTTOM: 'bottom',
  LEFT: 'left',
  RIGHT: 'right',
} as const;

export const LAYOUT_STORAGE_KEY = 'telemetry_drag_split_layout';

export const DROP_ZONE_THRESHOLD = 1 / 3;
