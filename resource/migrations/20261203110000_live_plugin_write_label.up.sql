UPDATE system_menu AS m
SET name = '写入 / Write'
FROM live_plugin AS p
WHERE m.id = p.write_menu_id AND m.name = '鍐欏叆 / Write';
