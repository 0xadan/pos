// Íconos de trazo del lienzo «POS desde cero» (viewBox 24, trazo 1,8). Los dibujos salen de los `.dc.html`; los
// círculos y rectángulos están pasados a `path`. Reglas de estado (SISTEMA.md): `reloj` solo para tiempo (esperando,
// pendiente); `prohibido` para apagado, no, de baja, anulada o terminada; `atencion` nunca acompaña una buena noticia.

const circulo = (cx: number, cy: number, r: number): string => `M${cx - r} ${cy}a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0z`

const rect = (x: number, y: number, w: number, h: number, r = 0): string =>
  r === 0
    ? `M${x} ${y}h${w}v${h}h${-w}z`
    : `M${x + r} ${y}h${w - 2 * r}a${r} ${r} 0 0 1 ${r} ${r}v${h - 2 * r}a${r} ${r} 0 0 1 ${-r} ${r}h${-(w - 2 * r)}a${r} ${r} 0 0 1 ${-r} ${-r}v${-(h - 2 * r)}a${r} ${r} 0 0 1 ${r} ${-r}z`

export const ICONOS = {
  listo: 'M5 12.5l4.5 4.5L19 7.5',
  atencion: 'M12 4l9 15.5H3L12 4zM12 10v4.5M12 17.2v.3',
  info: `${circulo(12, 12, 8.5)}M12 11v5.5M12 7.8v.3`,
  reloj: `${circulo(12, 12, 8.5)}M12 7.5V12l3 2`,
  prohibido: `${circulo(12, 12, 8.5)}M6 18L18 6`,
  'sin-internet': 'M4 10a12 12 0 0116 0M7 13.5a7.5 7.5 0 0110 0M10 17a3.2 3.2 0 014 0',
  abajo: 'M6 9l6 6 6-6',
  derecha: 'M9 6l6 6-6 6',
  cerrar: 'M6 6l12 12M18 6L6 18',
  mas: 'M12 5v14M5 12h14',
  menos: 'M5 12h14',
  puntos: `${circulo(6, 12, 1.2)}${circulo(12, 12, 1.2)}${circulo(18, 12, 1.2)}`,
  codigo: 'M4 5v14M7 5v14M10 5v14M13.5 5v14M16 5v14M20 5v14',
  buscar: `${circulo(11, 11, 6.5)}M16 16l4.5 4.5`,
  precio: `M4 4h7.5L20 12.5 12.5 20 4 11.5V4z${circulo(8.2, 8.2, 1.3)}`,
  porcentaje: `M6 18L18 6${circulo(7.5, 7.5, 2.2)}${circulo(16.5, 16.5, 2.2)}`,
  usuario: `${circulo(12, 8, 3.5)}M5 20c.8-3.6 3.5-5.5 7-5.5s6.2 1.9 7 5.5`,
  transferencia: 'M4 9h15l-3.5-3.5M20 15H5l3.5 3.5',
  nota: 'M5 4.5h14v10l-5 5H5v-15zM14 19.5v-5h5',
  teclado: `${rect(3, 6.5, 18, 11, 2)}M7 10.5h.1M10.3 10.5h.1M13.6 10.5h.1M17 10.5h.1M8 14h8`,
  candado: `${rect(5.5, 10.5, 13, 9, 1.5)}M8.5 10.5V8a3.5 3.5 0 017 0v2.5`,
  impresora: `M7 9V4.5h10V9${rect(4, 9, 16, 7.5, 1.5)}M7.5 14h9v5.5h-9z`,
  efectivo: `${rect(3, 6.5, 18, 11, 1.5)}${circulo(12, 12, 2.6)}`,
  qr: `${rect(4, 4, 6, 6)}${rect(14, 4, 6, 6)}${rect(4, 14, 6, 6)}M14 14h2.5v2.5H14zM18 18h2v2h-2zM18 14h2`,
  tarjeta: `${rect(3, 6, 18, 12, 2)}M3 10h18M7 14.5h4`,
  fiado: 'M5 4.5h11a3 3 0 013 3V20H8a3 3 0 01-3-3V4.5zM9 9h6M9 12.5h6',
  imagen: `${rect(4, 5, 16, 14, 1.5)}${circulo(9, 10, 1.6)}M4.5 17l4.5-4 3.5 3 2.5-2 4.5 4`,
  grupo: `${rect(4, 5, 7, 7, 1)}${rect(13, 5, 7, 7, 1)}${rect(8.5, 14, 7, 6, 1)}`,
  cajon: `${rect(3, 8, 18, 10, 1.5)}M9 13h6M6 8V5h12v3`,
} as const

export type NombreIcono = keyof typeof ICONOS
