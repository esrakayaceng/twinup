import { useState, useEffect } from 'react';
import { ResponsiveContainer, AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip } from 'recharts';

interface TrafficData {
  time: string;
  vehicleCount: number;
}

export const TrafficChart = () => {
  const [data, setData] = useState<TrafficData[]>([]);

  // Go Backend / WebSocket mantığıyla anlık veri akışını simüle eden kanca (SSE / WebSocket emülasyonu)
  useEffect(() => {
    // Grafik için ilk başlangıç verilerini dolduruyoruz
    const initialData: TrafficData[] = Array.from({ length: 10 }, (_, i) => ({
      time: new Date(Date.now() - (10 - i) * 3000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' }),
      vehicleCount: Math.floor(Math.random() * 60) + 40,
    }));
    setData(initialData);

    // Her 3 saniyede bir yeni bir "Araç Sayısı" verisi akışı sağlıyoruz
    const interval = setInterval(() => {
      const now = new Date();
      const timeStr = now.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' });
      const newCount = Math.floor(Math.random() * 80) + 40; // Anlık dalgalanan trafik verisi

      setData((prevData) => {
        // Grafikte sadece son 12 veriyi tutarak hafızayı optimize ediyoruz
        const updated = [...prevData, { time: timeStr, vehicleCount: newCount }];
        if (updated.length > 12) updated.shift();
        return updated;
      });
    }, 3000);

    return () => clearInterval(interval);
  }, []);

  // En güncel anlık araç sayısını çekiyoruz
  const currentCount = data[data.length - 1]?.vehicleCount || 0;

  return (
    <div style={{ background: '#1e293b', padding: '20px', borderRadius: '8px', border: '1px solid #334155' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
        <h3 style={{ margin: 0, color: '#f8fafc', fontSize: '16px' }}>Kavşak 1: Real-Time Araç Yoğunluğu</h3>
        <div style={{ background: '#0284c7', color: '#fff', padding: '4px 10px', borderRadius: '12px', fontSize: '12px', fontWeight: 'bold' }}>
          Canlı: {currentCount} Araç
        </div>
      </div>

      <div style={{ width: '100%', height: 220 }}>
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={data} margin={{ top: 10, right: 10, left: -20, bottom: 0 }}>
            <defs>
              <linearGradient id="colorTraffic" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor="#38bdf8" stopOpacity={0.4}/>
                <stop offset="95%" stopColor="#38bdf8" stopOpacity={0}/>
              </linearGradient>
            </defs>
            <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
            <XAxis dataKey="time" stroke="#94a3b8" style={{ fontSize: '10px' }} />
            <YAxis stroke="#94a3b8" style={{ fontSize: '10px' }} />
            <Tooltip contentStyle={{ background: '#0f172a', borderColor: '#334155', color: '#fff' }} />
            <Area type="monotone" dataKey="vehicleCount" stroke="#38bdf8" strokeWidth={2} fillOpacity={1} fill="url(#colorTraffic)" />
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};