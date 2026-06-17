import { useEffect, useState } from 'react';
import { Table, Button, Select, Space, Tag, Drawer, Input, message } from 'antd';
import { getOrderList, getOrderDetail, updateOrderStatus } from '../../api/order';

const statusMap: Record<string, { color: string; text: string }> = {
  pending: { color: 'default', text: '待支付' },
  paid: { color: 'blue', text: '已支付' },
  shipped: { color: 'orange', text: '已发货' },
  completed: { color: 'green', text: '已完成' },
  cancelled: { color: 'red', text: '已取消' },
};

const nextStatus: Record<string, string[]> = {
  pending: ['paid', 'cancelled'],
  paid: ['shipped', 'cancelled'],
  shipped: ['completed'],
};

export default function Orders() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [params, setParams] = useState({ page: 1, size: 10, status: '', keyword: '' });
  const [detail, setDetail] = useState<any>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);

  const fetchData = () => {
    setLoading(true);
    getOrderList(params).then((res: any) => {
      setData(res.data.list);
      setTotal(res.data.total);
    }).finally(() => setLoading(false));
  };

  useEffect(() => { fetchData(); }, [params]);

  const handleAction = (id: number, status: string) => {
    updateOrderStatus(id, status).then(() => { message.success('操作成功'); fetchData(); });
  };

  const showDetail = (id: number) => {
    getOrderDetail(id).then((res: any) => {
      setDetail(res.data);
      setDrawerOpen(true);
    });
  };

  const columns = [
    { title: '订单号', dataIndex: 'order_no' },
    { title: '金额', dataIndex: 'total_amount', render: (v: number) => `¥${v.toFixed(2)}` },
    {
      title: '状态', dataIndex: 'status',
      render: (v: string) => <Tag color={statusMap[v]?.color}>{statusMap[v]?.text || v}</Tag>,
    },
    { title: '创建时间', dataIndex: 'created_at', render: (v: string) => new Date(v).toLocaleString() },
    {
      title: '操作', width: 280,
      render: (_: any, r: any) => (
        <Space>
          <Button size="small" onClick={() => showDetail(r.id)}>详情</Button>
          {(nextStatus[r.status] || []).map((s) => (
            <Button key={s} size="small" type="primary" ghost onClick={() => handleAction(r.id, s)}>
              {statusMap[s]?.text || s}
            </Button>
          ))}
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Input.Search
          placeholder="搜索订单号"
          allowClear
          onSearch={(v) => setParams({ ...params, keyword: v, page: 1 })}
          style={{ width: 200 }}
        />
        <Select
          placeholder="筛选状态"
          allowClear
          style={{ width: 150 }}
          value={params.status || undefined}
          onChange={(v) => setParams({ ...params, status: v || '', page: 1 })}
          options={Object.entries(statusMap).map(([k, v]) => ({ label: v.text, value: k }))}
        />
      </Space>
      <Table rowKey="id" columns={columns} dataSource={data} loading={loading}
        pagination={{ total, current: params.page, pageSize: params.size, onChange: (p, s) => setParams({ ...params, page: p, size: s }) }}
      />
      <Drawer title="订单详情" open={drawerOpen} onClose={() => setDrawerOpen(false)} width={500}>
        {detail && (
          <div>
            <p><strong>订单号：</strong>{detail.order_no}</p>
            <p><strong>状态：</strong><Tag color={statusMap[detail.status]?.color}>{statusMap[detail.status]?.text}</Tag></p>
            <p><strong>总金额：</strong>¥{detail.total_amount?.toFixed(2)}</p>
            <p><strong>创建时间：</strong>{new Date(detail.created_at).toLocaleString()}</p>
            <h4>订单商品</h4>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ borderBottom: '1px solid #f0f0f0' }}>
                  <th>商品</th><th>单价</th><th>数量</th><th>小计</th>
                </tr>
              </thead>
              <tbody>
                {detail.items?.map((item: any) => (
                  <tr key={item.id} style={{ borderBottom: '1px solid #f0f0f0' }}>
                    <td>{item.product_name}</td>
                    <td>¥{item.price}</td>
                    <td>{item.quantity}</td>
                    <td>¥{(item.price * item.quantity).toFixed(2)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Drawer>
    </div>
  );
}
