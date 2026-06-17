import { useEffect, useState } from 'react';
import { Table, Button, Modal, Form, Input, InputNumber, Select, Space, Popconfirm, Tag, message, Tabs } from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import {
  getProductList, createProduct, updateProduct, deleteProduct, updateProductStatus,
  getCategories, createCategory, updateCategory, deleteCategory,
} from '../../api/product';

export default function Products() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [params, setParams] = useState({ page: 1, size: 10, keyword: '', category_id: '' });
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<any>(null);
  const [categories, setCategories] = useState<any[]>([]);
  const [catOpen, setCatOpen] = useState(false);
  const [catEditing, setCatEditing] = useState<any>(null);
  const [form] = Form.useForm();
  const [catForm] = Form.useForm();

  const fetchData = () => {
    setLoading(true);
    getProductList(params).then((res: any) => {
      setData(res.data.list);
      setTotal(res.data.total);
    }).finally(() => setLoading(false));
  };

  const fetchCategories = () => getCategories().then((res: any) => setCategories(res.data));

  useEffect(() => { fetchData(); fetchCategories(); }, [params]);

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '名称', dataIndex: 'name' },
    { title: '价格', dataIndex: 'price', render: (v: number) => `¥${v}` },
    { title: '库存', dataIndex: 'stock' },
    {
      title: '分类', dataIndex: 'category_id',
      render: (id: number) => categories.find((c) => c.id === id)?.name || '-',
    },
    {
      title: '状态', dataIndex: 'status',
      render: (v: number) => (
        <Tag color={v === 1 ? 'green' : 'red'}>{v === 1 ? '上架' : '下架'}</Tag>
      ),
    },
    {
      title: '操作', width: 280,
      render: (_: any, r: any) => (
        <Space>
          <Button size="small" onClick={() => { setEditing(r); form.setFieldsValue(r); setOpen(true); }}>编辑</Button>
          <Button
            size="small"
            onClick={() => updateProductStatus(r.id, r.status === 1 ? 0 : 1).then(fetchData)}
          >
            {r.status === 1 ? '下架' : '上架'}
          </Button>
          <Popconfirm title="确定删除？" onConfirm={() => deleteProduct(r.id).then(fetchData)}>
            <Button size="small" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  const handleSave = () => {
    form.validateFields().then((values) => {
      const isEdit = !!editing;
      const req = isEdit ? updateProduct(editing.id, values) : createProduct(values);
      req.then(() => { message.success(isEdit ? '修改成功' : '新增成功'); setOpen(false); form.resetFields(); setEditing(null); fetchData(); });
    });
  };

  const handleCatSave = () => {
    catForm.validateFields().then((values) => {
      const isEdit = !!catEditing;
      const req = isEdit ? updateCategory(catEditing.id, values) : createCategory(values);
      req.then(() => { message.success(isEdit ? '修改成功' : '新增成功'); setCatOpen(false); catForm.resetFields(); setCatEditing(null); fetchCategories(); });
    });
  };

  const catColumns = [
    { title: '名称', dataIndex: 'name' },
    { title: '排序', dataIndex: 'sort' },
    {
      title: '操作',
      render: (_: any, r: any) => (
        <Space>
          <Button size="small" onClick={() => { setCatEditing(r); catForm.setFieldsValue(r); setCatOpen(true); }}>编辑</Button>
          <Popconfirm title="确定删除？" onConfirm={() => deleteCategory(r.id).then(fetchCategories)}>
            <Button size="small" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Tabs defaultActiveKey="products" items={[
        {
          key: 'products', label: '商品管理',
          children: (
            <div>
              <Space style={{ marginBottom: 16 }}>
                <Input.Search
                  placeholder="搜索商品"
                  allowClear
                  onSearch={(v) => setParams({ ...params, keyword: v, page: 1 })}
                  style={{ width: 200 }}
                />
                <Select
                  placeholder="筛选分类"
                  allowClear
                  style={{ width: 150 }}
                  value={params.category_id ? Number(params.category_id) : undefined}
                  onChange={(v) => setParams({ ...params, category_id: v ? String(v) : '', page: 1 })}
                  options={categories.map((c) => ({ label: c.name, value: c.id }))}
                />
                <Button type="primary" icon={<PlusOutlined />} onClick={() => { setEditing(null); form.resetFields(); setOpen(true); }}>
                  新增商品
                </Button>
              </Space>
              <Table rowKey="id" columns={columns} dataSource={data} loading={loading}
                pagination={{ total, current: params.page, pageSize: params.size, onChange: (p, s) => setParams({ ...params, page: p, size: s }) }}
              />
              <Modal title={editing ? '编辑商品' : '新增商品'} open={open} onOk={handleSave} onCancel={() => { setOpen(false); setEditing(null); }} destroyOnClose>
                <Form form={form} layout="vertical">
                  <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
                  <Form.Item name="description" label="描述"><Input.TextArea rows={2} /></Form.Item>
                  <Form.Item name="price" label="价格" rules={[{ required: true }]}><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
                  <Form.Item name="stock" label="库存" rules={[{ required: true }]}><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
                  <Form.Item name="category_id" label="分类" rules={[{ required: true }]}>
                    <Select options={categories.map((c) => ({ label: c.name, value: c.id }))} />
                  </Form.Item>
                  <Form.Item name="images" label="图片URL"><Input placeholder="逗号分隔多个URL" /></Form.Item>
                </Form>
              </Modal>
            </div>
          ),
        },
        {
          key: 'categories', label: '分类管理',
          children: (
            <div>
              <Button type="primary" icon={<PlusOutlined />} style={{ marginBottom: 16 }} onClick={() => { setCatEditing(null); catForm.resetFields(); setCatOpen(true); }}>
                新增分类
              </Button>
              <Table rowKey="id" columns={catColumns} dataSource={categories} pagination={false} />
              <Modal title={catEditing ? '编辑分类' : '新增分类'} open={catOpen} onOk={handleCatSave} onCancel={() => { setCatOpen(false); setCatEditing(null); }} destroyOnClose>
                <Form form={catForm} layout="vertical">
                  <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
                  <Form.Item name="sort" label="排序"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
                </Form>
              </Modal>
            </div>
          ),
        },
      ]} />
    </div>
  );
}
