# -*- coding: utf-8 -*-
import pymssql
import sys
sys.stdout.reconfigure(encoding='utf-8')

P = dict(server="10.67.206.16", port=1433, user="sa", password="pass@word1")

def query(db, sql, *args):
    conn = pymssql.connect(**P, database=db, timeout=10)
    c = conn.cursor()
    c.execute(sql, args)
    rows = c.fetchall()
    conn.close()
    return rows

print("=" * 60)
print("B_CODEC 排查")

# 1. 检查所有风格数据库
print("\n[1] 所有风格数据库:")
styles = query("HT2_GLOBAL", "SELECT STYLE_CODE, STYLE_DB_NAME FROM G_STYLE")
for s in styles:
    print(f"    {s[0]} -> {s[1]}")

# 2. 在每个风格数据库中查 B_CODEC
print("\n[2] 各库 B_CODEC 记录数:")
for s in styles:
    try:
        cnt = query(s[1], "SELECT COUNT(*) FROM B_CODEC")
        print(f"    {s[1]} ({s[0]}): B_CODEC 共 {cnt[0][0]} 条")
    except Exception as e:
        print(f"    {s[1]} ({s[0]}): ERROR - {e}")

# 3. 在 HT2_GLOBAL 中查 B_CODEC
print("\n[3] HT2_GLOBAL 中是否有 B_CODEC?")
try:
    cnt = query("HT2_GLOBAL", "SELECT COUNT(*) FROM B_CODEC")
    print(f"    HT2_GLOBAL: B_CODEC 共 {cnt[0][0]} 条")
except Exception as e:
    print(f"    HT2_GLOBAL: 无 B_CODEC 表 - {e}")

# 4. 列出所有数据库中包含 CODEC 的表
print("\n[4] 搜索包含 CODEC 的表:")
for s in styles:
    try:
        tables = query(s[1], "SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_NAME LIKE '%%CODEC%%'")
        if tables:
            for t in tables:
                print(f"    {s[1]} ({s[0]}): {t[0]}")
    except:
        pass
# also check HT2_GLOBAL
try:
    tables = query("HT2_GLOBAL", "SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_NAME LIKE '%%CODEC%%'")
    for t in tables:
        print(f"    HT2_GLOBAL: {t[0]}")
except:
    pass

# 5. 查 G_SATELITE 中卫星 1245707 的信息
print("\n[5] 卫星 1245707 的完整信息:")
sat = query("HT2_GLOBAL",
    """SELECT s.SATELITE_GUID, s.SATELITE_NAME, s.SATELITE_SERIALNUM, s.SATELITE_DB_NAME,
       b.BATH_NAME, st.STYLE_CODE, st.STYLE_DB_NAME
       FROM G_SATELITE s
       JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
       JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
       WHERE s.SATELITE_SERIALNUM = %s""", 1245707)
for r in sat:
    print(f"    GUID={r[0]}, Name={r[1]}, SerialNum={r[2]}, SatDB={r[3]}, Bath={r[4]}, StyleCode={r[5]}, StyleDB={r[6]}")

print("\n" + "=" * 60)
print("排查完成")