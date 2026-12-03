UPDATE system_menu m SET status = 2
FROM live_plugin_repaired_read_menu r JOIN live_plugin p ON p.menu_id = r.menu_id
JOIN system_menu w ON w.id = p.write_menu_id
WHERE m.id = r.menu_id AND m.status = 1 AND NOT p.enabled AND w.status = 2;
DROP TABLE live_plugin_repaired_read_menu;
