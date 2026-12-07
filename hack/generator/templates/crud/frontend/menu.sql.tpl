-- <%.ChineseName%> 菜单 SQL
-- 生成时间 <%.Date%>

-- 列表页面菜单（id 自动生成）
INSERT INTO system_menu (parent_id, level, name, code, icon, route, component, redirect,
                           is_hidden, type, status, sort, created_by, updated_by, created_at, updated_at,
                           deleted_at, remark)
VALUES (<%.ParentId%>, '<%.Level%>', '<%.ChineseName%>列表', '<%.ModuleName%>:<%.VarName%>', 'lucide:list', '<%.ModuleName%>/<%.VarName%>', '<%.ModuleName%>/<%.VarName%>/index', '',
        2, 'M', 1, 0, 0, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL, '');

-- 按钮权限继承新建列表菜单的层级。
INSERT INTO system_menu (parent_id, level, name, code, icon, route, component, redirect,
                           is_hidden, type, status, sort, created_by, updated_by, created_at, updated_at,
                           deleted_at, remark)
SELECT parent.id, CONCAT(parent.level, parent.id, ','), buttons.name, buttons.code,
       '', '', '', '', 1, 'B', 1, 0, 0, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL, ''
FROM system_menu AS parent
CROSS JOIN (
    SELECT '<%.ChineseName%>列表' AS name, '<%.ModuleName%>:<%.VarName%>:index' AS code
    UNION ALL SELECT '<%.ChineseName%>回收站', '<%.ModuleName%>:<%.VarName%>:recycle'
    UNION ALL SELECT '<%.ChineseName%>保存', '<%.ModuleName%>:<%.VarName%>:save'
    UNION ALL SELECT '<%.ChineseName%>更新', '<%.ModuleName%>:<%.VarName%>:update'
    UNION ALL SELECT '<%.ChineseName%>删除', '<%.ModuleName%>:<%.VarName%>:delete'
    UNION ALL SELECT '<%.ChineseName%>读取', '<%.ModuleName%>:<%.VarName%>:read'
    UNION ALL SELECT '<%.ChineseName%>恢复', '<%.ModuleName%>:<%.VarName%>:recovery'
    UNION ALL SELECT '<%.ChineseName%>真实删除', '<%.ModuleName%>:<%.VarName%>:realDelete'
    UNION ALL SELECT '<%.ChineseName%>导入', '<%.ModuleName%>:<%.VarName%>:import'
    UNION ALL SELECT '<%.ChineseName%>导出', '<%.ModuleName%>:<%.VarName%>:export'
    UNION ALL SELECT '<%.ChineseName%>状态改变', '<%.ModuleName%>:<%.VarName%>:changeStatus'
) AS buttons
WHERE parent.id = (
    SELECT MAX(id) FROM system_menu WHERE code = '<%.ModuleName%>:<%.VarName%>'
);
