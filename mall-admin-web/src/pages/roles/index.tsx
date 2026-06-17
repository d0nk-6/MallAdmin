import { useEffect, useState } from 'react';
import { Table, Button, Modal, Form, Input, Checkbox, Space, Tag, message, Popconfirm } from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import { getRoleList, createRole, updateRole, deleteRole } from '../../api/role';

const allPermissions = [
  { value: 'dashboard', label: '数据看板' },
  { value: 'products', label: '商品管理' },
  { value: 'orders', label: '订单管理' },
  { value: 'users', label: '用户管理' },
  { value: 'roles', label: '角色管理' },
];

export default function Roles() {
  const [data, setData] = useState<any[]>([]);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<any>(null);
  const [form] = Form.useForm();
  const [checkedPerms, setCheckedPerms] = useState<string[]>([]);

  const fetchData = () => getRoleList().then((res: any) => setData(res.data));
  useEffect(() => { fetchData(); }, []);

  const openEdit = (role?: any) => {
    if (role) {
      setEditing(role);
      form.setFieldsValue(role);
      setCheckedPerms(JSON.parse(role.permissions || '[]'));
    } else {
      setEditing(null);
      form.resetFields();
      setCheckedPerms([]);
    }
    setOpen(true);
  };

  const handleSave = () => {
    form.validateFields().then((values) => {
      values.permissions = JSON.stringify(checkedPerms);
      const isEdit = !!editing;
      const req = isEdit ? updateRole(editing.id, values) : createRole(values);
      req.then(() => { message.success(isEdit ? '修改成功' : '新增成功'); setOpen(false); fetchData(); });
    });
  };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '角色名称', dataIndex: 'name' },
    {
      title: '权限', dataIndex: 'permissions',
      render: (v: string) => {
        const perms = JSON.parse(v || '[]');
        return perms.map((p: string) => <Tag key={p}>{allPermissions.find((ap) => ap.value === p)?.label || p}</Tag>);
      },
    },
    {
      title: '操作', width: 200,
      render: (_: any, r: any) => (
        <Space>
          <Button size="small" onClick={() => openEdit(r)}>编辑</Button>
          <Popconfirm title="确定删除？" onConfirm={() => deleteRole(r.id).then(fetchData)}>
            <Button size="small" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Button type="primary" icon={<PlusOutlined />} style={{ marginBottom: 16 }} onClick={() => openEdit()}>
        新增角色
      </Button>
      <Table rowKey="id" columns={columns} dataSource={data} pagination={false} />
      <Modal title={editing ? '编辑角色' : '新增角色'} open={open} onOk={handleSave} onCancel={() => setOpen(false)} destroyOnClose>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="角色名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item label="权限">
            <Checkbox.Group
              options={allPermissions}
              value={checkedPerms}
              onChange={(v) => setCheckedPerms(v as string[])}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
