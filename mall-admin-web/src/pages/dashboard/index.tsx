import { useEffect, useState } from 'react';
import { Row, Col, Card, Statistic } from 'antd';
import { ShoppingCartOutlined, UserOutlined, ShoppingOutlined, DollarOutlined } from '@ant-design/icons';
import ReactECharts from 'echarts-for-react';
import { getStats, getTrends } from '../../api/dashboard';

export default function Dashboard() {
  const [stats, setStats] = useState<any>({});
  const [trends, setTrends] = useState<any[]>([]);

  useEffect(() => {
    getStats().then((res: any) => setStats(res.data));
    getTrends().then((res: any) => setTrends(res.data));
  }, []);

  const chartOption = {
    xAxis: { type: 'category', data: trends.map((t) => t.date) },
    yAxis: { type: 'value' },
    series: [
      { name: '销售额', type: 'line', data: trends.map((t) => t.amount), smooth: true },
    ],
    tooltip: { trigger: 'axis' },
  };

  return (
    <div>
      <Row gutter={16}>
        <Col span={6}>
          <Card><Statistic title="总销售额" value={stats.total_sales} prefix={<DollarOutlined />} precision={2} /></Card>
        </Col>
        <Col span={6}>
          <Card><Statistic title="订单数" value={stats.order_count} prefix={<ShoppingCartOutlined />} /></Card>
        </Col>
        <Col span={6}>
          <Card><Statistic title="用户数" value={stats.user_count} prefix={<UserOutlined />} /></Card>
        </Col>
        <Col span={6}>
          <Card><Statistic title="商品数" value={stats.product_count} prefix={<ShoppingOutlined />} /></Card>
        </Col>
      </Row>
      <Card title="近7日销售趋势" style={{ marginTop: 16 }}>
        <ReactECharts option={chartOption} style={{ height: 400 }} />
      </Card>
    </div>
  );
}
