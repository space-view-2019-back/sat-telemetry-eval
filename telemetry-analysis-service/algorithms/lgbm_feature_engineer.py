"""
LightGBM 时序特征工程模块

从 satellite_predictor.py 的 FeatureEngineer 提取，去掉 GUI / StandardScaler 依赖。

关键约束：
- 训练和推理共用 _build_window_features()，保证特征顺序、数量、计算方式完全一致
- 特征维度固定（23 维），不随输入变化
- 不使用 StandardScaler（LightGBM 对尺度不敏感，省去一个需要持久化的对象）
"""
from __future__ import annotations

import numpy as np


class LgbmFeatureEngineer:
    """LightGBM 时序特征工程（无状态，线程安全）"""

    LOOKBACK = 20  # 回看窗口

    # 滞后步长列表（最后一个固定为 LOOKBACK）
    _LAGS = (1, 2, 3, 4, 5, 10, LOOKBACK)
    # 滚动窗口列表
    _WINDOWS = (5, 10, 20)

    # 特征名（顺序与 _build_window_features 输出一一对应）
    FEATURE_NAMES: list[str] = (
        [f"lag_{lag}" for lag in _LAGS]
        + [f"{stat}_{w}" for w in _WINDOWS for stat in ("mean", "std", "min", "max")]
        + ["diff_1", "diff_2", "pct_change_5", "trend_slope"]
    )

    def _build_window_features(self, window: np.ndarray) -> list[float]:
        """
        从长度为 LOOKBACK 的窗口计算特征向量。

        训练（build_train_features）与推理（build_predict_features）均调用此方法，
        保证两侧特征完全一致。

        特征（共 23 维）：
        - lag_1..lag_5, lag_10, lag_20          7 个滞后值
        - mean/std/min/max × {5,10,20}         12 个窗口统计
        - diff_1, diff_2                        2 个差分
        - pct_change_5                          1 个变化率
        - trend_slope                           1 个趋势斜率
        """
        window = np.asarray(window, dtype=float)
        feats: list[float] = []

        # 滞后特征
        for lag in self._LAGS:
            feats.append(float(window[-lag]))

        # 滚动统计（均值 / 标准差 / 最小 / 最大）
        for w in self._WINDOWS:
            sub = window[-w:]
            feats.append(float(np.mean(sub)))
            feats.append(float(np.std(sub)))
            feats.append(float(np.min(sub)))
            feats.append(float(np.max(sub)))

        # 一阶 / 二阶差分
        feats.append(float(window[-1] - window[-2]))
        feats.append(float(window[-2] - window[-3]))

        # 变化率（百分比）
        if window[-5] != 0:
            feats.append(float((window[-1] - window[-5]) / abs(window[-5]) * 100))
        else:
            feats.append(0.0)

        # 趋势斜率（最近 10 个点线性拟合）
        x_r = np.arange(10)
        slope = np.polyfit(x_r, window[-10:], 1)[0]
        feats.append(float(slope))

        return feats

    def build_predict_features(self, values: list[float]) -> np.ndarray | None:
        """
        输入最近 N 个观测值（N >= LOOKBACK，时间正序），
        输出一维特征向量（23 维），用于 model.predict()。

        数据点不足 LOOKBACK 时返回 None。
        """
        if values is None or len(values) < self.LOOKBACK:
            return None
        window = np.asarray(values, dtype=float)[-self.LOOKBACK:]
        return np.asarray(self._build_window_features(window), dtype=float)

    def build_train_features(self, series: np.ndarray) -> tuple[np.ndarray, np.ndarray]:
        """
        离线训练用：从完整序列构建特征矩阵 X 和目标 y。

        对每个位置 i（LOOKBACK <= i <= n-1），用 series[i-LOOKBACK:i] 作为窗口，
        series[i] 作为目标（预测下一步）。

        仅 scripts/offline_train.py 使用，服务推理时不调用此方法。
        """
        series = np.asarray(series, dtype=float)
        n = len(series)
        L = self.LOOKBACK

        features_list: list[list[float]] = []
        targets: list[float] = []

        for i in range(L, n):
            window = series[i - L:i]
            features_list.append(self._build_window_features(window))
            targets.append(float(series[i]))

        X = np.array(features_list, dtype=float)
        y = np.array(targets, dtype=float)
        return X, y
