// Cámara de la ficha del producto (RF-56, T-PC5-04): getUserMedia → un cuadro del <video> → JPEG. Todo fallo de la
// cámara (no hay, sin permiso, ocupada, el navegador no la ofrece) es «sin cámara»: el panel ofrece Reintentar y
// «Subir foto». El <video> usa srcObject (la CSP no deja blob:).

export type ResultadoCamara = { stream: MediaStream } | { error: 'sin_camara' }

type Dispositivos = Pick<MediaDevices, 'getUserMedia'>

export async function abrirCamara(dispositivos: Dispositivos | undefined = globalThis.navigator?.mediaDevices): Promise<ResultadoCamara> {
  if (dispositivos === undefined || typeof dispositivos.getUserMedia !== 'function') return { error: 'sin_camara' }
  try {
    const stream = await dispositivos.getUserMedia({ video: { width: { ideal: 1280 }, height: { ideal: 960 } }, audio: false })
    return { stream }
  } catch {
    return { error: 'sin_camara' }
  }
}

/** El cuadro actual del video como JPEG de calidad 0,9; null si el video no tiene cuadros o el navegador no pudo. */
export function capturarJPEG(video: HTMLVideoElement, crearCanvas: () => HTMLCanvasElement = () => document.createElement('canvas')): Promise<Blob | null> {
  const ancho = video.videoWidth
  const alto = video.videoHeight
  if (!(ancho > 0) || !(alto > 0)) return Promise.resolve(null)
  const canvas = crearCanvas()
  canvas.width = ancho
  canvas.height = alto
  const ctx = canvas.getContext('2d')
  if (ctx === null) return Promise.resolve(null)
  ctx.drawImage(video, 0, 0, ancho, alto)
  return new Promise((resolver) => canvas.toBlob((b) => resolver(b), 'image/jpeg', 0.9))
}

/** Apaga la cámara. */
export function detener(stream: MediaStream): void {
  for (const pista of stream.getTracks()) pista.stop()
}
