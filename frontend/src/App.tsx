import { AuthProvider } from './context/AuthContext';
import { Sidebar } from './components/Sidebar';
import { TrafficChart } from './components/TrafficChart';
import { LiveMap } from './components/LiveMap';

function App() {
  return (
    <AuthProvider>
      <div style={{ display: 'flex', background: '#0f172a', width: '100vw', height: '100vh', margin: 0, padding: 0, fontFamily: 'sans-serif', overflow: 'hidden' }}>
        
        {/* Sol Menü: Rol tabanlı çalışan Sidebar */}
        <Sidebar />
        
        {/* Sağ Panel: Canlı Grafik, Harita ve Bilgi Alanı */}
        <div style={{ flex: 1, padding: '30px', color: '#fff', boxSizing: 'border-box', overflowY: 'auto', display: 'flex', flexDirection: 'column', gap: '20px' }}>
          
          <div>
            <h1 style={{ marginTop: 0, marginBottom: '5px', color: '#f8fafc', fontSize: '24px' }}>TwinUp Dijital İkiz Yönetim Paneli</h1>
            <p style={{ color: '#94a3b8', fontSize: '13px', margin: 0 }}>
              Real-time veri akışları, MapLibre GL Coğrafi Bilgi Katmanları ve Yapay Zeka Entegrasyonu.
            </p>
          </div>

          {/* ÜST SIRA: Canlı Grafik ve AI Tahmin Kartı */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(400px, 1fr))', gap: '20px' }}>
            <TrafficChart />
            
            <div style={{ background: '#1e293b', padding: '20px', borderRadius: '8px', border: '1px solid #334155', display: 'flex', flexDirection: 'column', justifyContent: 'space-between' }}>
              <div>
                <h3 style={{ margin: 0, color: '#f8fafc', fontSize: '15px', marginBottom: '12px' }}>AI Projeksiyon ve Tahmin Raporu</h3>
                <div style={{ background: '#334155', padding: '12px', borderRadius: '6px', fontSize: '13px', lineHeight: '1.6' }}>
                  <strong style={{ color: '#ef4444' }}>Trend Durumu:</strong> Artış (Yüksek Yoğunluk Riski) <br />
                  <strong style={{ color: '#eab308' }}>5 Yıllık Tahmin:</strong> 89.01 Araç/Saat <br />
                  <strong style={{ color: '#22c55e' }}>10 Yıllık Tahmin:</strong> 99.35 Araç/Saat
                </div>
              </div>
              <p style={{ margin: '10px 0 0 0', fontSize: '12px', color: '#94a3b8', lineHeight: '1.4' }}>
                <strong>TwinUp Sistem Önerisi:</strong> Akıllı kavşak önceliklendirmesi ve dinamik şerit yönetimi planlaması sistem tarafından otomatik tavsiye edilmektedir.
              </p>
            </div>
          </div>

          {/* ALT SIRA: MapLibre GL Canlı Harita Modülü */}
          <div style={{ flex: 1, minHeight: '450px' }}>
            <LiveMap />
          </div>

        </div>

      </div>
    </AuthProvider>
  );
}

export default App;