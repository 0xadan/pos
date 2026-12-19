// RF-56 (T-PC5-04, tanda 1): lógica pura de la tarjeta «Foto» de la ficha (qué botones se ven, cuáles quedan
// deshabilitados, qué línea va debajo) y los avisos de error.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import {
  avisoDeErrorFoto,
  efectoError,
  partirAviso,
  estadoTarjetaFoto,
  ofrecerFotoSugerida,
  subirFotoDiferida,
  usarFotoSugeridaDiferida,
  type EntradaTarjetaFoto,
} from './fotoProducto'

const FOTO = '/api/productos/12/foto?v=ab12'
const base: EntradaTarjetaFoto = { fotoUrl: FOTO, esDueno: true, esperando: false, sinFondo: false, tope: false }
const con = (c: Partial<EntradaTarjetaFoto>): EntradaTarjetaFoto => ({ ...base, ...c })

describe('estadoTarjetaFoto', () => {
  it('sin foto: solo subir y webcam; sin Quitar fondo, Quitar foto ni línea de Google', () => {
    const e = estadoTarjetaFoto(con({ fotoUrl: null }))
    expect(e.tieneFoto).toBe(false)
    expect(e.subir).toEqual({ visible: true, deshabilitado: false })
    expect(e.webcam).toEqual({ visible: true, deshabilitado: false })
    expect(e.quitarFondo.visible).toBe(false)
    expect(e.quitar.visible).toBe(false)
    expect(e.lineaGoogle).toBe(false)
    expect(e.avisoTope).toBe(false)
  })

  it('con foto, Dueño: los cuatro botones habilitados y la línea de Google', () => {
    const e = estadoTarjetaFoto(base)
    expect(e.tieneFoto).toBe(true)
    expect(e.quitarFondo).toEqual({ visible: true, deshabilitado: false, texto: 'Quitar fondo' })
    expect(e.quitar).toEqual({ visible: true, deshabilitado: false })
    expect(e.lineaGoogle).toBe(true)
    expect(e.espera).toBe(false)
  })

  it('con foto, Cajero: sin Quitar fondo ni línea de Google ni aviso de tope', () => {
    const e = estadoTarjetaFoto(con({ esDueno: false, tope: true }))
    expect(e.quitarFondo.visible).toBe(false)
    expect(e.lineaGoogle).toBe(false)
    expect(e.avisoTope).toBe(false)
    expect(e.subir.visible && e.webcam.visible && e.quitar.visible).toBe(true)
  })

  it('esperando: los cuatro botones deshabilitados, fila de espera y sin línea de Google', () => {
    const e = estadoTarjetaFoto(con({ esperando: true }))
    expect(e.espera).toBe(true)
    expect(e.subir.deshabilitado && e.webcam.deshabilitado && e.quitarFondo.deshabilitado && e.quitar.deshabilitado).toBe(true)
    expect(e.lineaGoogle).toBe(false)
  })

  it('ya sin fondo: «✓ Sin fondo» deshabilitado y se va la línea de Google', () => {
    const e = estadoTarjetaFoto(con({ sinFondo: true }))
    expect(e.quitarFondo).toEqual({ visible: true, deshabilitado: true, texto: '✓ Sin fondo' })
    expect(e.lineaGoogle).toBe(false)
    expect(e.quitar.deshabilitado).toBe(false)
  })

  it('tope: Quitar fondo deshabilitado y el aviso ámbar ocupa el lugar de la línea', () => {
    const e = estadoTarjetaFoto(con({ tope: true }))
    expect(e.quitarFondo).toEqual({ visible: true, deshabilitado: true, texto: 'Quitar fondo' })
    expect(e.avisoTope).toBe(true)
    expect(e.lineaGoogle).toBe(false)
  })
})

function api(codigo: string, mensaje: string, estado: number): ErrorApi {
  return new ErrorApi(codigo, mensaje, estado)
}

describe('avisoDeErrorFoto', () => {
  it.each([
    ['ya_sin_fondo', 'Esta foto ya no tiene fondo.', 409],
    ['quitando_fondo', 'Ya se está quitando el fondo de esta foto.', 409],
  ])('%s va en tono info con el mensaje del backend', (codigo, mensaje, estado) => {
    expect(avisoDeErrorFoto(api(codigo, mensaje, estado))).toEqual({ tono: 'info', texto: mensaje })
  })

  it.each([
    ['foto_muy_grande', 'La foto pesa más de 5 MB. Elegí una más liviana.', 413],
    ['foto_invalida', 'La imagen no se pudo leer. Usá una foto JPG o PNG.', 400],
    ['foto_dimensiones', 'La foto es muy grande: hasta 4096 píxeles por lado.', 400],
    ['foto_no_guardada', 'No se pudo guardar la foto. Probá de nuevo.', 500],
    ['ia_no_disponible', 'No se pudo conectar con la IA. Probá más tarde.', 503],
    ['ia_clave_rechazada', 'La IA rechazó la clave. Revisala en Configuración.', 502],
    ['foto_cambio', 'La foto cambió mientras se quitaba el fondo. Probá de nuevo.', 409],
    ['sin_permiso', 'Solo el Dueño puede hacer esto.', 403],
  ])('%s va en tono error con el mensaje del backend tal cual', (codigo, mensaje, estado) => {
    expect(avisoDeErrorFoto(api(codigo, mensaje, estado))).toEqual({ tono: 'error', texto: mensaje })
  })

  it('el tope no va en el aviso de arriba: lo muestra la tarjeta', () => {
    expect(avisoDeErrorFoto(api('tope_quitar_fondo', 'Llegaste al tope de fondos quitados de hoy. Probá mañana.', 429))).toBeNull()
  })

  it('sin conexión y errores que no son de la API usan los mensajes de siempre', () => {
    expect(avisoDeErrorFoto(api('sin_conexion', 'lo que sea', 0))).toEqual({ tono: 'error', texto: MENSAJE_SIN_CONEXION })
    expect(avisoDeErrorFoto(new Error('raro'))).toEqual({ tono: 'error', texto: MENSAJE_GENERICO })
    expect(avisoDeErrorFoto('x')).toEqual({ tono: 'error', texto: MENSAJE_GENERICO })
  })
})

describe('efectoError', () => {
  it('ya_sin_fondo marca sinFondo; tope_quitar_fondo marca tope; el resto, nada', () => {
    expect(efectoError('ya_sin_fondo')).toBe('sinFondo')
    expect(efectoError('tope_quitar_fondo')).toBe('tope')
    expect(efectoError('ia_no_disponible')).toBeNull()
    expect(efectoError('quitando_fondo')).toBeNull()
  })
})

describe('partirAviso', () => {
  it('la primera oración va en negrita y el resto aparte', () => {
    expect(partirAviso('No se pudo conectar con la IA. Probá más tarde.')).toEqual({ fuerte: 'No se pudo conectar con la IA.', resto: 'Probá más tarde.' })
    expect(partirAviso('La foto pesa más de 5 MB. Elegí una más liviana.')).toEqual({ fuerte: 'La foto pesa más de 5 MB.', resto: 'Elegí una más liviana.' })
  })
  it('una sola oración queda entera; sin punto final también', () => {
    expect(partirAviso('Esto lo puede hacer solo el Dueño.')).toEqual({ fuerte: 'Esto lo puede hacer solo el Dueño.', resto: '' })
    expect(partirAviso('Sin conexión con el sistema')).toEqual({ fuerte: 'Sin conexión con el sistema', resto: '' })
  })
})

// T-DIS-21 (RF-56): la foto elegida en el alta se sube justo después de crear el producto.
describe('subirFotoDiferida', () => {
  it('sube la foto al producto recién creado y devuelve su ruta', async () => {
    const subir = vi.fn(async () => ({ fotoUrl: '/api/productos/9/foto', formato: 'jpg', ancho: 1, alto: 1 }))
    const foto = new Blob(['x'])
    const r = await subirFotoDiferida({ subir }, 9, foto)
    expect(subir).toHaveBeenCalledWith(9, foto)
    expect(r).toEqual({ fotoUrl: '/api/productos/9/foto', aviso: null })
  })
  it('si la subida falla, avisa que el producto sí se guardó', async () => {
    const subir = vi.fn(async () => {
      throw new ErrorApi('foto_invalida', 'La foto no sirve.', 400)
    })
    const r = await subirFotoDiferida({ subir }, 9, new Blob(['x']))
    expect(r.fotoUrl).toBeNull()
    expect(r.aviso).toEqual({ tono: 'error', texto: 'El producto se guardó, pero la foto no. La foto no sirve.' })
  })
})

// T-DIS-22 (RF-12, propuesta 0062, ADR 0080): foto que sugiere una fuente de códigos.
describe('usarFotoSugeridaDiferida (RF-12)', () => {
  const atribucion = { fuente: 'openfoodfacts', licencia: 'CC BY-SA 3.0', enlace: 'https://ficha.example/product/7790000000010' }
  it('pide la foto sugerida con el código del producto recién creado y devuelve su ruta y su atribución', async () => {
    const usarSugerida = vi.fn(async () => ({ fotoUrl: '/api/productos/9/foto?v=ab12', formato: 'jpeg', ancho: 400, alto: 300, atribucion }))
    const r = await usarFotoSugeridaDiferida({ usarSugerida }, 9, '7790000000010')
    expect(usarSugerida).toHaveBeenCalledWith(9, '7790000000010')
    expect(r).toEqual({ fotoUrl: '/api/productos/9/foto?v=ab12', atribucion, aviso: null })
  })
  it('si la fuente no responde, el producto queda creado y se avisa', async () => {
    const usarSugerida = vi.fn(async () => {
      throw new ErrorApi('foto_sugerida_no_disponible', 'No se pudo traer la foto sugerida. Probá de nuevo o subí una foto.', 502)
    })
    const r = await usarFotoSugeridaDiferida({ usarSugerida }, 9, '7790000000010')
    expect(r.fotoUrl).toBeNull()
    expect(r.atribucion).toBeNull()
    expect(r.aviso).toEqual({
      tono: 'error',
      texto: 'El producto se guardó, pero la foto no. No se pudo traer la foto sugerida. Probá de nuevo o subí una foto.',
    })
  })
  it('el Cajero vedado (403) también deja el producto creado', async () => {
    const usarSugerida = vi.fn(async () => {
      throw new ErrorApi('sin_permiso', 'Esto lo puede hacer solo el Dueño.', 403)
    })
    const r = await usarFotoSugeridaDiferida({ usarSugerida }, 9, '7790000000010')
    expect(r.aviso?.texto).toBe('El producto se guardó, pero la foto no. Esto lo puede hacer solo el Dueño.')
  })
})

describe('ofrecerFotoSugerida (RF-12)', () => {
  const base = { haySugerida: true, esDueno: true, elegida: false, rota: false, esperando: false }
  it('se ofrece al Dueño cuando hay sugerencia', () => {
    expect(ofrecerFotoSugerida(base)).toBe(true)
  })
  it('no se ofrece al Cajero, sin sugerencia, ya elegida, con la miniatura rota ni mientras se sube otra', () => {
    expect(ofrecerFotoSugerida({ ...base, esDueno: false })).toBe(false)
    expect(ofrecerFotoSugerida({ ...base, haySugerida: false })).toBe(false)
    expect(ofrecerFotoSugerida({ ...base, elegida: true })).toBe(false)
    expect(ofrecerFotoSugerida({ ...base, rota: true })).toBe(false)
    expect(ofrecerFotoSugerida({ ...base, esperando: true })).toBe(false)
  })
})
