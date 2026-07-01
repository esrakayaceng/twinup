export interface JWTClaims {
  sub: string;
  role: string;
  permissions: string[]; // Go backend'den (Faz 4) gelen yetkiler
  exp: number;
}

export interface MenuItem {
  title: string;
  path: string;
  icon: string;
  requiredPermission?: string; // Görmek için gereken spesifik yetki
}