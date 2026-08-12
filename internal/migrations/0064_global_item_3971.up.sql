INSERT INTO item_definition (
    item_index, name, mesh, req_level, req_str, req_int, req_dex, req_con,
    price, unique_code, position_code, extra, grade, source_row
)
VALUES (
    3971, 'LitillHeidrun(30days)', '198', 0, 0, 0, 0, 0,
    40000, 0, 16384, 0, 0,
    '3971,LitillHeidrun(30days),198,0.0.0.0.0,0,40000,16384,0,0'
)
ON CONFLICT (item_index) DO UPDATE SET
    name = EXCLUDED.name,
    mesh = EXCLUDED.mesh,
    req_level = EXCLUDED.req_level,
    req_str = EXCLUDED.req_str,
    req_int = EXCLUDED.req_int,
    req_dex = EXCLUDED.req_dex,
    req_con = EXCLUDED.req_con,
    price = EXCLUDED.price,
    unique_code = EXCLUDED.unique_code,
    position_code = EXCLUDED.position_code,
    extra = EXCLUDED.extra,
    grade = EXCLUDED.grade,
    source_row = EXCLUDED.source_row,
    updated_at = now();
