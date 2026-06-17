import { createBrowserRouter, Navigate } from 'react-router-dom';
import AuthGuard from './AuthGuard';
import MainLayout from '../layouts/MainLayout';
import Login from '../pages/login';
import Dashboard from '../pages/dashboard';
import Products from '../pages/products';
import Orders from '../pages/orders';
import Users from '../pages/users';
import Roles from '../pages/roles';

export const router = createBrowserRouter([
  {
    path: '/login',
    element: <Login />,
  },
  {
    path: '/',
    element: (
      <AuthGuard>
        <MainLayout />
      </AuthGuard>
    ),
    children: [
      { index: true, element: <Navigate to="/dashboard" replace /> },
      { path: 'dashboard', element: <Dashboard /> },
      { path: 'products', element: <Products /> },
      { path: 'orders', element: <Orders /> },
      { path: 'users', element: <Users /> },
      { path: 'roles', element: <Roles /> },
    ],
  },
]);
