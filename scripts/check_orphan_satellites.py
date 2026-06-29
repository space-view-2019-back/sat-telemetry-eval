import pymssql
import sys
sys.stdout.reconfigure(encoding='utf-8')

conn = pymssql.connect(host='10.67.206.16', port=1433, user='sa', password='pass@word1', database='HT2_GLOBAL', charset='utf8')
cursor = conn.cursor(as_dict=True)

# 检查哪些卫星的 PARENT_GUID 在 G_STYLE 表中不存在
print('=== 没有对应型号的卫星 ===')
cursor.execute('''
    SELECT
        sat.SATELITE_GUID,
        sat.SATELITE_NAME,
        sat.SATELITE_CODE,
        sat.PARENT_GUID,
        CASE WHEN st.STYLE_GUID IS NOT NULL THEN '有对应型号' ELSE '无对应型号' END as has_style
    FROM G_SATELITE sat
    LEFT JOIN G_STYLE st ON sat.PARENT_GUID = st.STYLE_GUID
    WHERE st.STYLE_GUID IS NULL
    ORDER BY sat.PARENT_GUID
''')
rows = cursor.fetchall()
print(f'共有 {len(rows)} 条卫星没有对应型号:')
for row in rows:
    print(f"  GUID: {row['SATELITE_GUID']}, Name: {row['SATELITE_NAME']}, Code: {row['SATELITE_CODE']}, ParentGUID: {row['PARENT_GUID']}")

# 统计 PARENT_GUID 分布
print('\n=== PARENT_GUID 分布统计 ===')
cursor.execute('''
    SELECT
        sat.PARENT_GUID,
        COUNT(*) as sat_count,
        CASE WHEN st.STYLE_GUID IS NOT NULL THEN st.STYLE_NAME ELSE '未知型号' END as style_name
    FROM G_SATELITE sat
    LEFT JOIN G_STYLE st ON sat.PARENT_GUID = st.STYLE_GUID
    GROUP BY sat.PARENT_GUID, st.STYLE_GUID, st.STYLE_NAME
    ORDER BY sat_count DESC
''')
parent_dist = cursor.fetchall()
print('PARENT_GUID 分布:')
for row in parent_dist:
    print(f"  PARENT_GUID: {row['PARENT_GUID']}, 型号: {row['style_name']}, 卫星数量: {row['sat_count']}")

# 检查 G_STYLE 表中的 STYLE_GUID
print('\n=== G_STYLE 表中的 STYLE_GUID ===')
cursor.execute('''
    SELECT STYLE_GUID, STYLE_NAME, STYLE_CODE
    FROM G_STYLE
    ORDER BY STYLE_GUID
''')
styles = cursor.fetchall()
print(f'共有 {len(styles)} 个型号:')
for style in styles:
    print(f"  GUID: {style['STYLE_GUID']}, Name: {style['STYLE_NAME']}, Code: {style['STYLE_CODE']}")

# 检查是否有卫星指向不存在的型号
print('\n=== 检查数据完整性 ===')
cursor.execute('''
    SELECT DISTINCT sat.PARENT_GUID
    FROM G_SATELITE sat
    WHERE sat.PARENT_GUID NOT IN (SELECT STYLE_GUID FROM G_STYLE)
''')
orphan_parents = cursor.fetchall()
print(f'有 {len(orphan_parents)} 个 PARENT_GUID 在 G_STYLE 表中不存在:')
for row in orphan_parents:
    print(f"  PARENT_GUID: {row['PARENT_GUID']}")

# 检查这些孤儿 PARENT_GUID 对应的卫星
if orphan_parents:
    print('\n=== 孤儿卫星详情 ===')
    for parent in orphan_parents[:5]:
        cursor.execute('''
            SELECT SATELITE_GUID, SATELITE_NAME, SATELITE_CODE, PARENT_GUID
            FROM G_SATELITE
            WHERE PARENT_GUID = %s
        ''', (parent['PARENT_GUID'],))
        sats = cursor.fetchall()
        print(f"PARENT_GUID {parent['PARENT_GUID']} 下的卫星:")
        for sat in sats:
            print(f"  - {sat['SATELITE_NAME']} ({sat['SATELITE_CODE']})")

conn.close()
