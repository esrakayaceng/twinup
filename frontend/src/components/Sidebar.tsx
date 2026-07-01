import React from 'react';
import { useAuth } from '../context/AuthContext';
import type { MenuItem } from '../types/auth';
import * as Icons from 'lucide-react';

const menuItems: MenuItem[] = [
  { title: 'Canlı Harita', path: '/map', icon: 'Map', requiredPermission: 'view_map' },
  { title: 'Analitik Raporlar', path: '/reports', icon: 'BarChart2', requiredPermission: 'create_report' },
  { title: 'Kullanıcı Yönetimi', path: '/users', icon: 'Users', requiredPermission: 'manage_users' },
  { title: 'Hava Kalitesi', path: '/air', icon: 'Wind', requiredPermission: 'view_air_quality' },
];

export const Sidebar: React.FC = () => {
  const { user, hasPermission, loginAsAdmin, loginAsOperator } = useAuth();

  return (
    <div style={{ width: '260px', height: '100vh', background: '#1e293b', color: '#fff', padding: '20px', display: 'flex', flexDirection: 'column', justifyContent: 'space-between', boxSizing: 'border-box' }}>
      <div>
        <h2 style={{ fontSize: '20px', marginBottom: '30px', color: '#38bdf8' }}>TwinUp Panel</h2>
        
        <div style={{ marginBottom: '20px', fontSize: '11px', background: '#334155', padding: '10px', borderRadius: '4px', lineHeight: '1.5' }}>
          <strong>Rol:</strong> {user?.role.toUpperCase()} <br />
          <strong>Yetkiler:</strong> <span style={{ color: '#cbd5e1' }}>{user?.permissions.join(', ')}</span>
        </div>

        <nav>
          <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
            {menuItems.map((item) => {
              // RBAC Filtresi: Yetki yoksa menü elemanını gizle
              if (item.requiredPermission && !hasPermission(item.requiredPermission)) {
                return null;
              }

              const IconComponent = (Icons as any)[item.icon];

              return (
                <li key={item.path} style={{ padding: '12px 10px', marginBottom: '8px', background: '#334155', borderRadius: '6px', display: 'flex', alignItems: 'center', cursor: 'pointer' }}>
                  {IconComponent && <IconComponent size={18} style={{ marginRight: '10px', color: '#38bdf8' }} />}
                  <span style={{ fontSize: '14px' }}>{item.title}</span>
                </li>
              );
            })}
          </ul>
        </nav>
      </div>

      <div style={{ borderTop: '1px solid #334155', paddingTop: '15px' }}>
        <p style={{ fontSize: '12px', color: '#94a3b8', marginBottom: '10px' }}>RBAC Simülasyonu:</p>
        <button onClick={loginAsAdmin} style={{ width: '100%', padding: '8px', marginBottom: '6px', background: '#0284c7', color: '#fff', border: 'none', borderRadius: '4px', cursor: 'pointer', fontWeight: 'bold' }}>Admin Girişi</button>
        <button onClick={loginAsOperator} style={{ width: '100%', padding: '8px', background: '#eab308', color: '#000', border: 'none', borderRadius: '4px', cursor: 'pointer', fontWeight: 'bold' }}>Operatör Girişi</button>
      </div>
    </div>
  );
};