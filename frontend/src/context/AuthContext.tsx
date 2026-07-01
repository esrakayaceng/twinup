import React, { createContext, useContext, useState, useEffect } from 'react';
import type { JWTClaims } from '../types/auth';

interface AuthContextType {
  user: JWTClaims | null;
  hasPermission: (permission: string) => boolean;
  loginAsAdmin: () => void;
  loginAsOperator: () => void;
  logout: () => void;
}

const AuthContext = createContext<AuthContextType | null>(null);

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<JWTClaims | null>(null);

  useEffect(() => {
    loginAsAdmin(); // Varsayılan olarak Admin başlatıyoruz (Test kolaylığı)
  }, []);

  const loginAsAdmin = () => {
    setUser({
      sub: "1",
      role: "admin",
      permissions: ["view_map", "create_report", "manage_users", "view_air_quality"],
      exp: Math.floor(Date.now() / 1000) + 3600
    });
  };

  const loginAsOperator = () => {
    setUser({
      sub: "2",
      role: "operator",
      permissions: ["view_map"], // Kısıtlı yetki
      exp: Math.floor(Date.now() / 1000) + 3600
    });
  };

  const logout = () => setUser(null);

  const hasPermission = (permission: string) => {
    if (!user) return false;
    return user.permissions.includes(permission);
  };

  return (
    <AuthContext.Provider value={{ user, hasPermission, loginAsAdmin, loginAsOperator, logout }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) throw new Error('useAuth must be used within an AuthProvider');
  return context;
};