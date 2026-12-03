-- Record only read menus repaired by this one-time transition for rollback.
CREATE TABLE live_plugin_repaired_read_menu (menu_id bigint PRIMARY KEY);
WITH repaired AS (
    UPDATE system_menu m SET status = 1
    FROM live_plugin p JOIN system_menu w ON w.id = p.write_menu_id
    WHERE m.id = p.menu_id AND p.page_abi = 2 AND NOT p.enabled
      AND m.status = 2 AND w.status = 2
    RETURNING m.id
)
INSERT INTO live_plugin_repaired_read_menu SELECT id FROM repaired;
