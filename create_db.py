import psycopg2
from psycopg2 import sql

# 数据库连接配置
conn_config = {
    'host': '10.67.206.150',
    'port': '5432',
    'user': 'postgres',
    'password': '123456',
    'dbname': 'postgres'  # 连接到默认的 postgres 数据库
}

try:
    # 连接到 postgres 数据库
    conn = psycopg2.connect(**conn_config)
    conn.autocommit = True  # 创建数据库需要 autocommit 模式
    cursor = conn.cursor()
    
    # 创建数据库
    db_name = 'sat_telemetry_eval'
    cursor.execute(sql.SQL("CREATE DATABASE {}").format(sql.Identifier(db_name)))
    print(f"数据库 {db_name} 创建成功")
    
    cursor.close()
    conn.close()
except Exception as e:
    print(f"创建数据库失败: {e}")
