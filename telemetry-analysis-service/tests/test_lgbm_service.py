"""
LgbmModelService 单元测试

用临时目录训练并保存一个真实的小 LightGBM 模型，
验证：加载 / 缓存命中 / 模型缺失异常 / 多步预测 / 模型列表 / 缓存失效。
"""
import sys
import os
sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

import tempfile
from pathlib import Path

import lightgbm as lgb
import numpy as np

from algorithms.lgbm_feature_engineer import LgbmFeatureEngineer
from services.lgbm_service import LgbmModelService, ModelNotFoundError

SERIAL_NUM = 7  # 卫星编号（对应 G_SATELITE.SATELITE_SERIALNUM）
PARAM_CODE = "JG0001"  # 参数编码（对应 B_PARAM.PARA_CODE）


def _train_tiny_model(tmp_root: Path) -> Path:
    """在临时目录训练并保存一个小模型，返回模型文件路径"""
    rng = np.random.default_rng(42)
    t = np.arange(300)
    series = 23.0 + 0.01 * t + np.sin(t / 5) + rng.normal(0, 0.05, 300)

    fe = LgbmFeatureEngineer()
    X, y = fe.build_train_features(series)

    booster = lgb.train(
        {"objective": "regression", "metric": "rmse", "verbose": -1, "num_threads": 1, "seed": 42},
        lgb.Dataset(X, label=y),
        num_boost_round=30,
    )

    model_path = tmp_root / str(SERIAL_NUM) / f"{PARAM_CODE}.lgb.txt"
    model_path.parent.mkdir(parents=True, exist_ok=True)
    booster.save_model(str(model_path))
    return model_path


def _make_service() -> tuple[LgbmModelService, Path]:
    tmp = Path(tempfile.mkdtemp(prefix="lgbm_test_"))
    model_root = tmp / "lgbm"
    _train_tiny_model(model_root)
    return LgbmModelService(model_root=str(model_root)), model_root


def test_load_and_cache():
    """首次加载成功；第二次命中缓存（同一实例）"""
    svc, _ = _make_service()
    m1 = svc.get_model(SERIAL_NUM, PARAM_CODE)
    m2 = svc.get_model(SERIAL_NUM, PARAM_CODE)
    assert isinstance(m1, lgb.Booster)
    assert m1 is m2  # 缓存命中


def test_model_not_found():
    """不存在的模型抛 ModelNotFoundError"""
    svc, _ = _make_service()
    try:
        svc.get_model(999, "NO_CODE")
        assert False, "应当抛出 ModelNotFoundError"
    except ModelNotFoundError as e:
        assert "NO_CODE.lgb.txt" in str(e)


def test_predict_multistep():
    """多步预测：步数正确、值有限、range 一致"""
    svc, root = _make_service()
    values = (23.0 + np.sin(np.arange(25) / 5)).tolist()
    result = svc.predict(SERIAL_NUM, PARAM_CODE, values, steps=10)

    assert result["satelite_serialnum"] == SERIAL_NUM
    assert result["param_code"] == PARAM_CODE
    assert result["current_value"] == values[-1]
    assert len(result["predictions"]) == 10
    assert all(np.isfinite(p) for p in result["predictions"])
    assert result["prediction_range"]["min"] == min(result["predictions"])
    assert result["prediction_range"]["max"] == max(result["predictions"])
    assert result["model_file"].endswith(f"{SERIAL_NUM}/{PARAM_CODE}.lgb.txt")

    # 预测值应在训练数据量级附近（23 ± 几度），不应发散
    assert all(15 < p < 35 for p in result["predictions"]), result["predictions"]


def test_predict_missing_model():
    svc, _ = _make_service()
    try:
        svc.predict(999, "NO_CODE", [1.0] * 20, steps=5)
        assert False
    except ModelNotFoundError:
        pass


def test_list_models():
    """list_models 扫描目录，loaded 状态随缓存变化；非数字目录被跳过"""
    svc, root = _make_service()

    # 造一个非数字目录名，应被 list_models 跳过
    (root / "not_a_number").mkdir(exist_ok=True)
    (root / "not_a_number" / "JA0001.lgb.txt").touch()

    models = svc.list_models()
    assert len(models) == 1
    assert models[0]["satelite_serialnum"] == SERIAL_NUM
    assert isinstance(models[0]["satelite_serialnum"], int)
    assert models[0]["param_code"] == PARAM_CODE
    assert models[0]["loaded"] is False

    svc.get_model(SERIAL_NUM, PARAM_CODE)
    models = svc.list_models()
    assert models[0]["loaded"] is True


def test_reload_model():
    """reload_model 清除缓存后重新加载（实例不同）"""
    svc, _ = _make_service()
    m1 = svc.get_model(SERIAL_NUM, PARAM_CODE)
    svc.reload_model(SERIAL_NUM, PARAM_CODE)
    m2 = svc.get_model(SERIAL_NUM, PARAM_CODE)
    assert m1 is not m2


def test_empty_model_root():
    """模型根目录不存在时 list_models 返回空列表"""
    svc = LgbmModelService(model_root="definitely_not_exists_dir")
    assert svc.list_models() == []


if __name__ == "__main__":
    tests = [
        test_load_and_cache,
        test_model_not_found,
        test_predict_multistep,
        test_predict_missing_model,
        test_list_models,
        test_reload_model,
        test_empty_model_root,
    ]
    for fn in tests:
        fn()
        print("PASS:", fn.__name__)
    print("全部通过")
