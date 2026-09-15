"""
LgbmFeatureEngineer 单元测试

验证：
1. 特征维度固定 = FEATURE_NAMES 长度（23 维）
2. 训练特征与推理特征完全一致（同一窗口两种入口输出相等）
3. 数据点不足 LOOKBACK 时返回 None
"""
import numpy as np

from algorithms.lgbm_feature_engineer import LgbmFeatureEngineer


def _make_series(n: int = 50, seed: int = 42) -> np.ndarray:
    """生成带趋势和噪声的模拟序列"""
    rng = np.random.default_rng(seed)
    t = np.arange(n)
    return 23.0 + 0.05 * t + np.sin(t / 3) + rng.normal(0, 0.1, n)


def test_feature_dimension():
    """特征维度 = FEATURE_NAMES 长度"""
    fe = LgbmFeatureEngineer()
    values = _make_series(25).tolist()

    feats = fe.build_predict_features(values)
    assert feats is not None
    assert feats.ndim == 1
    assert feats.shape[0] == len(LgbmFeatureEngineer.FEATURE_NAMES)


def test_train_predict_consistency():
    """关键约束：训练特征与推理特征对同一窗口必须完全一致"""
    fe = LgbmFeatureEngineer()
    series = _make_series(21)  # 恰好产出 1 个训练样本：窗口 [0:20]，目标 [20]

    X, y = fe.build_train_features(series)
    assert X.shape == (1, len(LgbmFeatureEngineer.FEATURE_NAMES))
    assert y.shape == (1,)
    assert y[0] == float(series[20])

    # 推理入口用同一个窗口
    predict_feats = fe.build_predict_features(series[:20].tolist())
    assert predict_feats is not None

    np.testing.assert_array_equal(X[0], predict_feats)


def test_train_predict_consistency_long_series():
    """
    长序列：训练矩阵第 k 行的窗口 = series[i-L:i]（目标为 series[i]），
    与「喂入 series[:i] 调推理入口」的输出必须完全一致。
    """
    fe = LgbmFeatureEngineer()
    series = _make_series(100)
    L = LgbmFeatureEngineer.LOOKBACK

    X, _ = fe.build_train_features(series)
    assert X.shape[0] == 100 - L

    # 训练最后一行窗口 series[79:99]（series[99] 是目标）
    # 等价于推理入口吃 series[:99]（取最后 20 个点）
    predict_feats = fe.build_predict_features(series[:-1].tolist())
    np.testing.assert_array_equal(X[-1], predict_feats)

    # 再抽查中间一行：i=50，窗口 series[30:50]
    k = 50 - L
    predict_feats_mid = fe.build_predict_features(series[:50].tolist())
    np.testing.assert_array_equal(X[k], predict_feats_mid)


def test_insufficient_data_returns_none():
    """数据点 < LOOKBACK 返回 None"""
    fe = LgbmFeatureEngineer()
    assert fe.build_predict_features([1.0] * 19) is None
    assert fe.build_predict_features([]) is None


def test_exactly_lookback_ok():
    """恰好 LOOKBACK 个点可用"""
    fe = LgbmFeatureEngineer()
    feats = fe.build_predict_features([1.0] * 20)
    assert feats is not None
    assert feats.shape[0] == len(LgbmFeatureEngineer.FEATURE_NAMES)


def test_no_nan_features():
    """正常输入不产生 NaN / Inf"""
    fe = LgbmFeatureEngineer()
    feats = fe.build_predict_features(_make_series(30).tolist())
    assert np.all(np.isfinite(feats))
