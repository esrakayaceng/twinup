import { useEffect, useRef, useState } from 'react';
import maplibregl from 'maplibre-gl';
import 'maplibre-gl/dist/maplibre-gl.css';

// Haritayı projenin odağı olan Konya merkezli başlatıyoruz
const KONYA_COORDS: [number, number] = [32.4924, 37.8749];

interface Vehicle {
  id: number;
  name: string;
  coords: [number, number];
  speed: number;
}

export const LiveMap = () => {
  const mapContainerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<maplibregl.Map | null>(null);
  const markersRef = useRef<maplibregl.Marker[]>([]);
  
  // Katman görünürlük durumları
  const [showVehicles, setShowVehicles] = useState(true);
  const [showHeatmap, setShowHeatmap] = useState(true);

  // Canlı Araç Verileri (Simüle edilmiş)
  const [vehicles, setVehicles] = useState<Vehicle[]>([
    { id: 1, name: 'Otobüs - Hat 42', coords: [32.4900, 37.8760], speed: 45 },
    { id: 2, name: 'Tramvay - Kampüs Hattı', coords: [32.4950, 37.8800], speed: 35 },
    { id: 3, name: 'Atık Toplama Aracı', coords: [32.4850, 37.8710], speed: 20 },
  ]);

  // Haritanın İlk Kurulumu
  useEffect(() => {
    if (!mapContainerRef.current) return;

    mapRef.current = new maplibregl.Map({
      container: mapContainerRef.current,
      style: 'https://demotiles.maplibre.org/style.json', // Açık kaynaklı standart altlık harita şablonu
      center: KONYA_COORDS,
      zoom: 13,
    });

    // Harita kontrollerini ekle (Zoom in/out)
    mapRef.current.addControl(new maplibregl.NavigationControl(), 'top-right');

    return () => {
      mapRef.current?.remove();
    };
  }, []);

  // Araçların Harita Üzerinde Canlı Hareket Etmesi (Real-time Akış Simülasyonu)
  useEffect(() => {
    if (!mapRef.current) return;

    // Önceki markerları temizle
    markersRef.current.forEach(m => m.remove());
    markersRef.current = [];

    if (showVehicles) {
      vehicles.forEach(vehicle => {
        // Araç ikonu için özel HTML elementi oluşturuyoruz
        const el = document.createElement('div');
        el.className = 'vehicle-marker';
        el.style.width = '16px';
        el.style.height = '16px';
        el.style.backgroundColor = vehicle.name.includes('Tramvay') ? '#eab308' : '#0284c7';
        el.style.borderRadius = '50%';
        el.style.border = '2px solid #fff';
        el.style.boxShadow = '0 0 8px rgba(0,0,0,0.5)';
        el.style.cursor = 'pointer';

        // Tıklandığında açılacak bilgi penceresi (Popup)
        const popup = new maplibregl.Popup({ offset: 25 }).setHTML(
          `<div style="color: #000; font-family: sans-serif; font-size: 12px;">
            <strong>${vehicle.name}</strong><br/>
            Hız: ${vehicle.speed} km/s<br/>
            Durum: Canlı Akışta
          </div>`
        );

        const marker = new maplibregl.Marker(el)
          .setLngLat(vehicle.coords)
          .setPopup(popup)
          .addTo(mapRef.current!);

        markersRef.current.push(marker);
      });
    }
  }, [vehicles, showVehicles]);

  // Her 4 saniyede bir araçların koordinatlarını hafifçe değiştirerek canlı akışı tetikliyoruz
  useEffect(() => {
    const interval = setInterval(() => {
      setVehicles(prev =>
        prev.map(v => ({
          ...v,
          coords: [
            v.coords[0] + (Math.random() - 0.5) * 0.002,
            v.coords[1] + (Math.random() - 0.5) * 0.002
          ],
          speed: Math.floor(Math.random() * 20) + 25
        }))
      );
    }, 4000);

    return () => clearInterval(interval);
  }, []);

  return (
    <div style={{ background: '#1e293b', padding: '20px', borderRadius: '8px', border: '1px solid #334155', height: '100%', display: 'flex', flexDirection: 'column' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
        <h3 style={{ margin: 0, color: '#f8fafc', fontSize: '16px' }}>Canlı Dijital İkiz Haritası</h3>
        
        {/* Katman Kontrol Menüsü (Layers Switcher) */}
        <div style={{ display: 'flex', gap: '10px' }}>
          <button 
            onClick={() => setShowVehicles(!showVehicles)} 
            style={{ padding: '4px 10px', fontSize: '12px', borderRadius: '4px', border: 'none', cursor: 'pointer', background: showVehicles ? '#0284c7' : '#475569', color: '#fff' }}
          >
            🚗 Araç Katmanı: {showVehicles ? 'Açık' : 'Kapalı'}
          </button>
          <button 
            onClick={() => setShowHeatmap(!showHeatmap)} 
            style={{ padding: '4px 10px', fontSize: '12px', borderRadius: '4px', border: 'none', cursor: 'pointer', background: showHeatmap ? '#ef4444' : '#475569', color: '#fff' }}
          >
            🔥 Hava Kalitesi (Heatmap): {showHeatmap ? 'Açık' : 'Kapalı'}
          </button>
        </div>
      </div>

      {/* Haritanın Render Edileceği Alan */}
      <div style={{ flex: 1, position: 'relative', minHeight: '350px', borderRadius: '6px', overflow: 'hidden' }}>
        <div ref={mapContainerRef} style={{ width: '100%', height: '100%', position: 'absolute' }} />
        
        {/* Hava Kalitesi Isı Haritası Simülasyon Katmanı Overlay'i */}
        {showHeatmap && (
          <div style={{
            position: 'absolute',
            top: '20px',
            left: '20px',
            background: 'rgba(239, 68, 68, 0.15)',
            border: '2px dashed #ef4444',
            borderRadius: '50%',
            width: '180px',
            height: '180px',
            pointerEvents: 'none',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            color: '#ef4444',
            fontSize: '11px',
            fontWeight: 'bold',
            textAlign: 'center'
          }}>
            Hava Kalitesi Ölçüm Bölgesi<br/>(Sensör Verisi: Optimize)
          </div>
        )}
      </div>
    </div>
  );
};