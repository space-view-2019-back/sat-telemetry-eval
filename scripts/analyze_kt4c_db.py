#!/usr/bin/env python3
"""
SQL Server 数据库分析脚本
连接到 KT_4_C 数据库并分析其结构
"""

import pymssql
import sys
from typing import List, Dict, Any

# 数据库连接配置
DB_CONFIG = {
    'host': '10.67.206.16',
    'port': 1433,
    'user': 'sa',
    'password': 'pass@word1',
    'database': 'KT_4_C',  # 目标数据库
    'charset': 'utf8'
}


def get_connection(database: str = None) -> pymssql.Connection:
    """创建数据库连接"""
    config = DB_CONFIG.copy()
    if database:
        config['database'] = database
    try:
        conn = pymssql.connect(**config)
        return conn
    except Exception as e:
        print(f"连接失败: {e}")
        sys.exit(1)


def execute_query(conn: pymssql.Connection, query: str) -> List[Dict[str, Any]]:
    """执行查询并返回结果"""
    cursor = conn.cursor(as_dict=True)
    cursor.execute(query)
    return cursor.fetchall()


def list_databases(conn: pymssql.Connection) -> List[str]:
    """列出所有数据库"""
    query = "SELECT name FROM sys.databases ORDER BY name"
    results = execute_query(conn, query)
    return [r['name'] for r in results]


def list_tables(conn: pymssql.Connection) -> List[Dict[str, Any]]:
    """列出当前数据库的所有表"""
    query = """
    SELECT
        s.name AS schema_name,
        t.name AS table_name,
        t.create_date,
        t.modify_date,
        p.rows AS row_count
    FROM sys.tables t
    INNER JOIN sys.schemas s ON t.schema_id = s.schema_id
    LEFT JOIN sys.partitions p ON t.object_id = p.object_id AND p.index_id IN (0, 1)
    ORDER BY s.name, t.name
    """
    return execute_query(conn, query)


def get_table_columns(conn: pymssql.Connection, schema: str, table: str) -> List[Dict[str, Any]]:
    """获取表的列信息"""
    query = f"""
    SELECT
        c.column_id,
        c.name AS column_name,
        tp.name AS data_type,
        c.max_length,
        c.precision,
        c.scale,
        c.is_nullable,
        c.is_identity,
        CASE
            WHEN pk.column_id IS NOT NULL THEN 1
            ELSE 0
        END AS is_primary_key,
        dc.definition AS default_value
    FROM sys.columns c
    INNER JOIN sys.types tp ON c.user_type_id = tp.user_type_id
    LEFT JOIN (
        SELECT ic.column_id, ic.object_id
        FROM sys.index_columns ic
        INNER JOIN sys.indexes i ON ic.object_id = i.object_id AND ic.index_id = i.index_id
        WHERE i.is_primary_key = 1
    ) pk ON c.object_id = pk.object_id AND c.column_id = pk.column_id
    LEFT JOIN sys.default_constraints dc ON c.default_object_id = dc.object_id
    WHERE c.object_id = OBJECT_ID('{schema}.{table}')
    ORDER BY c.column_id
    """
    return execute_query(conn, query)


def get_table_indexes(conn: pymssql.Connection, schema: str, table: str) -> List[Dict[str, Any]]:
    """获取表的索引信息"""
    query = f"""
    SELECT
        i.name AS index_name,
        i.type_desc,
        i.is_unique,
        i.is_primary_key,
        STRING_AGG(c.name, ', ') WITHIN GROUP (ORDER BY ic.key_ordinal) AS columns
    FROM sys.indexes i
    INNER JOIN sys.index_columns ic ON i.object_id = ic.object_id AND i.index_id = ic.index_id
    INNER JOIN sys.columns c ON ic.object_id = c.object_id AND ic.column_id = c.column_id
    WHERE i.object_id = OBJECT_ID('{schema}.{table}')
    GROUP BY i.name, i.type_desc, i.is_unique, i.is_primary_key
    ORDER BY i.name
    """
    return execute_query(conn, query)


def get_table_foreign_keys(conn: pymssql.Connection, schema: str, table: str) -> List[Dict[str, Any]]:
    """获取表的外键信息"""
    query = f"""
    SELECT
        fk.name AS fk_name,
        COL_NAME(fkc.parent_object_id, fkc.parent_column_id) AS parent_column,
        OBJECT_SCHEMA_NAME(fk.referenced_object_id) AS referenced_schema,
        OBJECT_NAME(fk.referenced_object_id) AS referenced_table,
        COL_NAME(fkc.referenced_object_id, fkc.referenced_column_id) AS referenced_column
    FROM sys.foreign_keys fk
    INNER JOIN sys.foreign_key_columns fkc ON fk.object_id = fkc.constraint_object_id
    WHERE fk.parent_object_id = OBJECT_ID('{schema}.{table}')
    ORDER BY fk.name
    """
    return execute_query(conn, query)


def get_database_size(conn: pymssql.Connection) -> Dict[str, Any]:
    """获取数据库大小信息"""
    query = """
    SELECT
        DB_NAME() AS database_name,
        SUM(size * 8.0 / 1024) AS total_size_mb,
        SUM(CASE WHEN type = 0 THEN size * 8.0 / 1024 ELSE 0 END) AS data_size_mb,
        SUM(CASE WHEN type = 1 THEN size * 8.0 / 1024 ELSE 0 END) AS log_size_mb
    FROM sys.database_files
    """
    results = execute_query(conn, query)
    return results[0] if results else {}


def get_table_sizes(conn: pymssql.Connection) -> List[Dict[str, Any]]:
    """获取表的大小信息"""
    query = """
    SELECT
        s.name AS schema_name,
        t.name AS table_name,
        p.rows AS row_count,
        SUM(a.total_pages) * 8 / 1024 AS total_space_mb,
        SUM(a.used_pages) * 8 / 1024 AS used_space_mb,
        (SUM(a.total_pages) - SUM(a.used_pages)) * 8 / 1024 AS unused_space_mb
    FROM sys.tables t
    INNER JOIN sys.schemas s ON t.schema_id = s.schema_id
    INNER JOIN sys.indexes i ON t.object_id = i.object_id
    INNER JOIN sys.partitions p ON i.object_id = p.object_id AND i.index_id = p.index_id
    INNER JOIN sys.allocation_units a ON p.partition_id = a.container_id
    GROUP BY s.name, t.name, p.rows
    ORDER BY total_space_mb DESC
    """
    return execute_query(conn, query)


def analyze_database():
    """主分析函数"""
    print("=" * 60)
    print("SQL Server 数据库分析工具")
    print("=" * 60)

    # 连接到 master 数据库以列出所有数据库
    print("\n[1] 连接到 SQL Server...")
    conn = get_connection('master')

    # 列出所有数据库
    print("\n[2] 可用数据库列表:")
    databases = list_databases(conn)
    for i, db in enumerate(databases, 1):
        print(f"  {i:2d}. {db}")

    # 检查 KT_4_C 是否存在
    if 'KT_4_C' not in databases:
        print(f"\n错误: 数据库 'KT_4_C' 不存在!")
        print("可用的数据库:", databases)
        conn.close()
        return

    print(f"\n[3] 切换到数据库: KT_4_C")
    conn.close()
    conn = get_connection('KT_4_C')

    # 获取数据库大小
    print("\n[4] 数据库大小信息:")
    db_size = get_database_size(conn)
    print(f"  数据库名称: {db_size.get('database_name', 'N/A')}")
    print(f"  总大小: {db_size.get('total_size_mb', 0):.2f} MB")
    print(f"  数据大小: {db_size.get('data_size_mb', 0):.2f} MB")
    print(f"  日志大小: {db_size.get('log_size_mb', 0):.2f} MB")

    # 列出所有表
    print("\n[5] 数据库表列表:")
    tables = list_tables(conn)
    print(f"  共 {len(tables)} 个表\n")

    # 显示表信息
    print("  表名                                          | 行数    | 创建时间")
    print("-" * 80)
    for table in tables[:20]:  # 只显示前20个表
        schema = table['schema_name']
        name = table['table_name']
        rows = table.get('row_count', 0) or 0
        created = table.get('create_date', 'N/A')
        if created and created != 'N/A':
            created = created.strftime('%Y-%m-%d %H:%M')
        print(f"  {schema}.{name:<40} | {rows:>8,} | {created}")

    if len(tables) > 20:
        print(f"\n  ... 还有 {len(tables) - 20} 个表未显示")

    # 获取表大小统计
    print("\n[6] 表大小统计 (Top 10):")
    table_sizes = get_table_sizes(conn)
    print("  表名                                          | 行数      | 总大小(MB) | 已用(MB)")
    print("-" * 85)
    for ts in table_sizes[:10]:
        schema = ts['schema_name']
        name = ts['table_name']
        rows = ts.get('row_count', 0) or 0
        total = ts.get('total_space_mb', 0) or 0
        used = ts.get('used_space_mb', 0) or 0
        print(f"  {schema}.{name:<40} | {rows:>10,} | {total:>10.2f} | {used:>8.2f}")

    # 分析前5个表的详细结构
    print("\n[7] 表结构详细分析 (前5个表):")
    print("=" * 60)

    for i, table in enumerate(tables[:5], 1):
        schema = table['schema_name']
        name = table['table_name']

        print(f"\n[表 {i}] {schema}.{name}")
        print("-" * 50)

        # 获取列信息
        columns = get_table_columns(conn, schema, name)
        print("  列信息:")
        print(f"  {'列名':<25} | {'类型':<15} | {'可空':<6} | {'主键':<6} | {'标识':<6}")
        print("  " + "-" * 70)
        for col in columns:
            col_name = col['column_name']
            data_type = col['data_type']
            nullable = '是' if col['is_nullable'] else '否'
            pk = '是' if col['is_primary_key'] else '否'
            identity = '是' if col['is_identity'] else '否'

            # 处理数据类型长度
            if data_type in ('varchar', 'nvarchar', 'char', 'nchar'):
                max_length = col['max_length']
                if data_type.startswith('n'):
                    max_length = max_length // 2
                data_type = f"{data_type}({max_length})" if max_length > 0 else f"{data_type}(max)"

            print(f"  {col_name:<25} | {data_type:<15} | {nullable:<6} | {pk:<6} | {identity:<6}")

        # 获取索引信息
        indexes = get_table_indexes(conn, schema, name)
        if indexes:
            print(f"\n  索引 ({len(indexes)} 个):")
            for idx in indexes:
                unique = '唯一' if idx['is_unique'] else '非唯一'
                pk = ' (主键)' if idx['is_primary_key'] else ''
                print(f"    - {idx['index_name']} ({idx['type_desc']}, {unique}{pk})")
                print(f"      列: {idx['columns']}")

        # 获取外键信息
        foreign_keys = get_table_foreign_keys(conn, schema, name)
        if foreign_keys:
            print(f"\n  外键 ({len(foreign_keys)} 个):")
            for fk in foreign_keys:
                print(f"    - {fk['fk_name']}: {fk['parent_column']} -> {fk['referenced_schema']}.{fk['referenced_table']}.{fk['referenced_column']}")

    # 统计信息汇总
    print("\n" + "=" * 60)
    print("[8] 统计信息汇总:")
    print(f"  - 总表数: {len(tables)}")
    print(f"  - 总行数: {sum(t.get('row_count', 0) or 0 for t in tables):,}")
    print(f"  - 数据库总大小: {db_size.get('total_size_mb', 0):.2f} MB")

    # 列出所有表供后续分析
    print("\n[9] 完整表列表:")
    for i, table in enumerate(tables, 1):
        schema = table['schema_name']
        name = table['table_name']
        rows = table.get('row_count', 0) or 0
        print(f"  {i:3d}. {schema}.{name} ({rows:,} 行)")

    conn.close()
    print("\n" + "=" * 60)
    print("分析完成!")
    print("=" * 60)


if __name__ == '__main__':
    analyze_database()
