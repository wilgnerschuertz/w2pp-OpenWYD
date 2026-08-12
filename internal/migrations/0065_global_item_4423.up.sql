INSERT INTO item_definition (
    item_index, name, mesh, req_level, req_str, req_int, req_dex, req_con,
    price, unique_code, position_code, extra, grade, source_row
)
VALUES (
    4423, 'SnowMint_Costume', '2885', 0, 0, 0, 0, 0,
    1200, 0, 4096, 0, 0,
    '4423,SnowMint_Costume,2885,0.0.0.0.0,0,1200,4096,0,0'
)
ON CONFLICT (item_index) DO UPDATE SET
    name = EXCLUDED.name, mesh = EXCLUDED.mesh, price = EXCLUDED.price,
    position_code = EXCLUDED.position_code, source_row = EXCLUDED.source_row,
    updated_at = now();
