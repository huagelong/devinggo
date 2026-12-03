UPDATE system_menu AS m
SET name = '鍐欏叆 / Write'
FROM live_plugin AS p
WHERE m.id = p.write_menu_id AND m.name = '写入 / Write';
