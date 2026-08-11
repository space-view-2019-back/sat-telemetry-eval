"""
LightGBM 离线训练脚本（独立运行，不属于 FastAPI 服务）

用法：
    # 单文件训练（satelite-serialnum 为卫星编号，param-code 为参数编码 PARA_CODE）
    python scripts/offline_train.py \
        --satelite-serialnum 1245705 --param-code JG0001 \
        --csv data/1245705_JG0001.csv \
        --output models/lgbm/1245705/JG0001.lgb.txt

    # 批量训练（csv-dir 下每个 {param_code}.csv 训练一个模型）
    python scripts/offline_train.py \
        --satelite-serialnum 1245705 \
        --csv-dir data/sat_1245705/ \
        --output-dir models/lgbm/1245705/

    # 生成演示数据 CSV（测试用，模拟轨道周期温度曲线）
    python scripts/offline_train.py --gen-demo-csv data/demo_1001.csv

CSV 格式要求（两列，时间列用于排序）：
    satellite_time,param_value
    2026-07-01 00:00:00,23.1
    ...
"""
from __future__ import annotations

import argparse
import math
import random
import sys
from datetime import datetime, timedelta
from pathlib import Path

# 允许从项目根目录直接运行：python scripts/offline_train.py
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import lightgbm as lgb
import numpy as np
import pandas as pd
from sklearn.metrics import mean_absolute_error, mean_squared_error, r2_score
from sklearn.model_selection import train_test_split

from algorithms.lgbm_feature_engineer import LgbmFeatureEngineer

# 训练参数（与 satellite_predictor.py 保持一致）
LGBM_PARAMS = {
    "objective": "regression",
    "metric": "rmse",
    "boosting_type": "gbdt",
    "num_leaves": 31,
    "learning_rate": 0.05,
    "feature_fraction": 0.8,
    "bagging_fraction": 0.8,
    "bagging_freq": 5,
    "verbose": -1,
    "num_threads": 2,
    "seed": 42,
}
NUM_BOOST_ROUND = 500
EARLY_STOPPING_ROUNDS = 50

MIN_SAMPLES = 100  # 特征样本数下限（太少没有训练意义）


def train_one(csv_path: Path, output_path: Path) -> bool:
    """
    训练单个模型并保存。

    返回 R² 是否达标（>= 0.7）。
    """
    df = pd.read_csv(csv_path)
    missing = {"satellite_time", "param_value"} - set(df.columns)
    if missing:
        raise ValueError(f"{csv_path} 缺少必需列: {missing}")

    # 按时间排序后只用 param_value 列
    df = df.sort_values("satellite_time")
    series = df["param_value"].to_numpy(dtype=float)

    fe = LgbmFeatureEngineer()
    X, y = fe.build_train_features(series)

    if len(X) < MIN_SAMPLES:
        raise ValueError(
            f"{csv_path} 有效样本仅 {len(X)} 条（< {MIN_SAMPLES}），数据量不足"
        )

    # 时序数据不打乱，末尾 20% 作验证集
    X_train, X_val, y_train, y_val = train_test_split(
        X, y, test_size=0.2, shuffle=False
    )

    train_set = lgb.Dataset(X_train, label=y_train, feature_name=fe.FEATURE_NAMES)
    val_set = lgb.Dataset(
        X_val, label=y_val, reference=train_set, feature_name=fe.FEATURE_NAMES
    )

    booster = lgb.train(
        LGBM_PARAMS,
        train_set,
        num_boost_round=NUM_BOOST_ROUND,
        valid_sets=[val_set],
        valid_names=["valid"],
        callbacks=[
            lgb.early_stopping(EARLY_STOPPING_ROUNDS),
            lgb.log_evaluation(period=0),
        ],
    )

    y_pred = booster.predict(X_val)
    rmse = float(np.sqrt(mean_squared_error(y_val, y_pred)))
    mae = float(mean_absolute_error(y_val, y_pred))
    r2 = float(r2_score(y_val, y_pred))

    print(f"  训练样本: {len(X_train)}  验证样本: {len(X_val)}  "
          f"迭代轮数: {booster.best_iteration or NUM_BOOST_ROUND}")
    print(f"  RMSE: {rmse:.4f}  MAE: {mae:.4f}  R2: {r2:.4f}")

    ok = r2 >= 0.7
    if not ok:
        print(f"  [警告] R2 = {r2:.4f} < 0.7，模型拟合效果不佳，建议增加数据量或检查数据质量")

    output_path.parent.mkdir(parents=True, exist_ok=True)
    booster.save_model(str(output_path))
    print(f"  模型已保存: {output_path}")
    return ok


def generate_demo_csv(path: Path, hours: float = 48, interval_seconds: int = 30,
                      seed: int = 42) -> None:
    """
    生成演示数据 CSV（模拟卫星温度：轨道正弦周期 + 缓慢漂移 + 噪声 + 偶发异常）

    数据模型与 satellite_predictor.py 的 SatelliteDataSimulator 一致。
    """
    rng = random.Random(seed)
    samples_per_orbit = 180  # 约 90 分钟轨道周期
    base_time = datetime(2026, 7, 26, 0, 0, 0)
    total = int(hours * 3600 / interval_seconds)

    base_temp = 23.0
    amplitude = 8.0 + rng.uniform(-1, 1)
    phase = rng.uniform(0, 2 * math.pi)

    rows = []
    for t in range(total):
        current_time = base_time + timedelta(seconds=t * interval_seconds)
        elapsed_hours = t * interval_seconds / 3600

        orbit_temp = amplitude * math.sin(2 * math.pi * t / samples_per_orbit + phase)
        drift = 0.02 * elapsed_hours
        noise = rng.gauss(0, 0.3)
        anomaly = rng.uniform(-15, 15) if rng.random() < 0.002 else 0

        value = round(base_temp + orbit_temp + drift + noise + anomaly, 4)
        rows.append((current_time.strftime("%Y-%m-%d %H:%M:%S"), value))

    path.parent.mkdir(parents=True, exist_ok=True)
    pd.DataFrame(rows, columns=["satellite_time", "param_value"]).to_csv(
        path, index=False
    )
    print(f"演示数据已生成: {path}（{total} 行）")


def main() -> int:
    parser = argparse.ArgumentParser(description="LightGBM 离线训练脚本")
    parser.add_argument("--satelite-serialnum", type=int,
                        help="卫星编号（G_SATELITE.SATELITE_SERIALNUM，仅用于日志显示）")

    single = parser.add_argument_group("单文件模式")
    single.add_argument("--param-code", help="参数编码（B_PARAM.PARA_CODE，如 JG0001）")
    single.add_argument("--csv", type=Path, help="输入 CSV 文件路径")
    single.add_argument("--output", type=Path, help="输出模型文件路径")

    batch = parser.add_argument_group("批量模式")
    batch.add_argument("--csv-dir", type=Path, help="输入 CSV 目录（{param_code}.csv）")
    batch.add_argument("--output-dir", type=Path, help="输出模型目录（{param_code}.lgb.txt）")

    parser.add_argument("--gen-demo-csv", type=Path,
                        help="生成演示数据 CSV 后退出（测试用）")
    args = parser.parse_args()

    # 演示数据生成
    if args.gen_demo_csv:
        generate_demo_csv(args.gen_demo_csv)
        return 0

    # 单文件模式
    if args.csv and args.output:
        if args.param_code is None:
            parser.error("单文件模式需要 --param-code")
        print(f"=== 训练 {args.satelite_serialnum or '?'}/{args.param_code} ===")
        try:
            ok = train_one(args.csv, args.output)
        except Exception as e:
            print(f"  [失败] {e}")
            return 1
        return 0 if ok else 2

    # 批量模式
    if args.csv_dir and args.output_dir:
        if not args.csv_dir.is_dir():
            parser.error(f"--csv-dir 不存在: {args.csv_dir}")
        csv_files = sorted(args.csv_dir.glob("*.csv"))
        if not csv_files:
            print(f"目录中没有 CSV 文件: {args.csv_dir}")
            return 1

        failed = []
        for csv_file in csv_files:
            param_code = csv_file.stem  # 文件名（去 .csv 后缀）即参数编码
            if not param_code:
                print(f"[跳过] 无效文件名: {csv_file.name}")
                continue
            print(f"=== 训练 {args.satelite_serialnum or '?'}/{param_code} ===")
            try:
                ok = train_one(csv_file, args.output_dir / f"{param_code}.lgb.txt")
                if not ok:
                    failed.append((param_code, "R2 不达标"))
            except Exception as e:
                print(f"  [失败] {e}")
                failed.append((param_code, str(e)))

        print(f"\n批量训练完成: 成功 {len(csv_files) - len(failed)}，失败 {len(failed)}")
        for param_code, reason in failed:
            print(f"  - {param_code}: {reason}")
        return 1 if failed else 0

    parser.print_help()
    return 1


if __name__ == "__main__":
    sys.exit(main())
