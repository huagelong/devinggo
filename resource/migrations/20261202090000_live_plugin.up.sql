CREATE TABLE live_plugin (
 id varchar(32) PRIMARY KEY, title varchar(50) NOT NULL, version integer NOT NULL,
 enabled boolean NOT NULL DEFAULT true, wasm text NOT NULL, html text NOT NULL,
 menu_id bigint NOT NULL REFERENCES system_menu(id), write_menu_id bigint NOT NULL REFERENCES system_menu(id)
);
CREATE TABLE live_plugin_state (
 plugin_id varchar(32) NOT NULL REFERENCES live_plugin(id), user_id bigint NOT NULL,
 state jsonb NOT NULL DEFAULT 'null', PRIMARY KEY (plugin_id,user_id)
);
INSERT INTO system_menu(parent_id,level,name,code,type,status,is_hidden) VALUES
(4508,',0,1000,4508,','部署在线模块','system:systemModules:deploy','B',1,1);
