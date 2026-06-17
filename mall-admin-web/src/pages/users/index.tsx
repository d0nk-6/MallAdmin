import { useEffect, useState } from 'react';
import { Table, Button, Modal, Form, Input, Select, Space, Tag, message } from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import { getUserList, createUser, updateUser, updateUserStatus } from '../../api/user';
import { getRoleList } from '../../api/role';

export default function Users() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [params, setParams] = useState({ page: 1, size: 10, keyword: '' });
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<any>(null);
  const [roles, setRoles] = useState<any[]>([]);
  const [form] = Form.useForm();

  const fetchData = () => {
    setLoading(true);
    getUserList(params).then((res: any) => {
      setData(res.data.list);
      setTotal(res.data.total);
    }).finally(() => setLoading(false));
  };

  useEffect(() => { fetchData(); getRoleList().then((res: any) => setRoles(res.data)); }, [params]);

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '用户名', dataIndex: 'username' },
    { title: '邮箱', dataIndex: 'email' },
    {
      title: '角色', dataIndex: 'role_id',
      render: (id: number) => roles.find((r) => r.id === id)?.name || '-',
    },
    {
      title: '状态', dataIndex: 'status',
      render: (v: number) => <Tag color={v === 1 ? 'green' : 'red'}>{v === 1 ? '启用' : '禁用'}</Tag>,
    },
    {
      title: '操作', width: 220,
      render: (_: any, r: any) => (
        <Space>
          <Button size="small" onClick={() => { setEditing(r); form.setFieldsValue({ ...r, password: '' }); setOpen(true); }}>编辑</Button>
          <Button
            size="small"
            danger={r.status === 1}
            onClick={() => updateUserStatus(r.id, r.status === 1 ? 0 : 1).then(fetchData)}
          >
            {r.status === 1 ? '禁用' : '启用'}
          </Button>
        </Space>
      ),
    },
  ];

  const handleSave = () => {
    form.validateFields().then((values) => {
      const isEdit = !!editing;
      const req = isEdit ? updateUser(editing.id, values) : createUser(values);
      req.then(() => { message.success(isEdit ? '修改成功' : '新增成功'); setOpen(false); form.resetFields(); setEditing(null); fetchData(); });
    });
  };

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Input.Search
          placeholder="搜索用户名/邮箱"
          allowClear
          onSearch={(v) => setParams({ ...params, keyword: v, page: 1 })}
          style={{ width: 200 }}
        />
        <Button type="primary" icon={<PlusOutlined />} onClick={() => { setEditing(null); form.resetFields(); setOpen(true); }}>
          新增用户
        </Button>
      </Space>
      <Table rowKey="id" columns={columns} dataSource={data} loading={loading}
        pagination={{ total, current: params.page, pageSize: params.size, onChange: (p, s) => setParams({ ...params, page: p, size: s }) }}
      />
      <Modal title={editing ? '编辑用户' : '新增用户'} open={open} onOk={handleSave} onCancel={() => { setOpen(false); setEditing(null); }} destroyOnClose>
        <Form form={form} layout="vertical">
          <Form.Item name="username" label="用户名" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="email" label="邮箱"><Input /></Form.Item>
          <Form.Item name="password" label="密码" rules={editing ? [] : [{ required: true, message: '请输入密码' }]}>
            <Input.Password placeholder={editing ? '留空则不修改' : ''} />
          </Form.Item>
          <Form.Item name="role_id" label="角色" rules={[{ required: true }]}>
            <Select options={roles.map((r) => ({ label: r.name, value: r.id }))} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
