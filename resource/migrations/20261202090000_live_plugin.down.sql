DELETE FROM system_role_menu WHERE menu_id IN (SELECT menu_id FROM live_plugin UNION SELECT write_menu_id FROM live_plugin UNION SELECT id FROM system_menu WHERE code='system:systemModules:deploy');
CREATE TEMP TABLE retiring_plugin_menus AS SELECT menu_id,write_menu_id FROM live_plugin;
DROP TABLE live_plugin_state,live_plugin;
DELETE FROM system_menu WHERE id IN (SELECT write_menu_id FROM retiring_plugin_menus UNION SELECT menu_id FROM retiring_plugin_menus) OR code='system:systemModules:deploy';
DROP TABLE retiring_plugin_menus;
