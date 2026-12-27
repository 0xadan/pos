// T-PC4-03 (b). RF-25 RN-07 CP-19 @PC-4 HU-06: lógica pura de la sección Backup (diseno.md, decisiones 5 a 7).
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import type { Backup, ConexionDrive, EstadoSubida, SubidaBackup } from './backupsApi'
import {
  MOTIVOS_SUBIDA,
  debeSondearDrive,
  debeSondearLista,
  fechaHoraFila,
  insigniaBackup,
  motivoSubida,
  partirAviso,
  esErrorDeDatos,
  faltaContrasena,
  textoErrorConectar,
  segundaLinea,
  tamanoMB,
  tarjetaDrive,
  urlSinWww,
  venceTexto,
  vencido,
} from './backupDrive'

// 14/12 21:40 en Buenos Aires = 15/12 00:40 UTC.
const CREADO_EN = '2026-12-15T00:40:00Z'
const AHORA = new Date('2026-12-15T00:45:00Z')

function subida(estado: EstadoSubida, extra: Partial<SubidaBackup> = {}): SubidaBackup {
  return { estado, ultimoError: '', intentos: 0, proximoIntento: null, subidoEn: null, ...extra }
}

function fila(extra: Partial<Backup> = {}): Backup {
  return {
    id: 1,
    turnoId: 214,
    estado: 'CREADO',
    archivo: 'b.pos',
    tamanoBytes: 3_355_443,
    error: '',
    creadoEn: CREADO_EN,
    subida: subida('SUBIDO'),
    ...extra,
  }
}

describe('insigniaBackup (decisión 6)', () => {
  it.each([
    ['SUBIENDO', 'info', '… Subiendo'],
    ['PENDIENTE', 'aviso', '! Pendiente'],
    ['ERROR', 'error', '✕ No se guardó'],
    ['SUBIDO', 'exito', '✓ Subido'],
  ] as const)('CREADO con subida %s → %s «%s»', (estado, tono, texto) => {
    expect(insigniaBackup(fila({ subida: subida(estado) }))).toEqual({ tono, texto })
  })

  it('CREADO sin subida (Z hecho sin Drive) → neutra «Solo en esta PC»', () => {
    expect(insigniaBackup(fila({ subida: null }))).toEqual({ tono: 'neutra', texto: 'Solo en esta PC' })
  })

  it('FALLIDO → «✕ Sin backup»', () => {
    expect(insigniaBackup(fila({ estado: 'FALLIDO', subida: null }))).toEqual({ tono: 'error', texto: '✕ Sin backup' })
  })

  it('SIN_FRASE → «✕ Sin backup» (sin texto nuevo)', () => {
    expect(insigniaBackup(fila({ estado: 'SIN_FRASE', subida: null }))).toEqual({ tono: 'error', texto: '✕ Sin backup' })
  })
})

describe('motivos de ultimo_error (decisión 7)', () => {
  it.each([
    ['sin_red', 'Sin internet'],
    ['limite', 'Google pide esperar'],
    ['servidor', 'Google no responde'],
    ['drive_lleno', 'Drive lleno'],
    ['archivo_faltante', 'Falta el archivo en esta PC'],
    ['archivo_alterado', 'El archivo cambió'],
    ['rechazado', 'Google lo rechazó'],
  ])('%s → %s', (codigo, texto) => {
    expect(motivoSubida(codigo)).toBe(texto)
  })

  it('la lista es la cerrada del backend (7 códigos)', () => {
    expect(Object.keys(MOTIVOS_SUBIDA)).toHaveLength(7)
  })

  it('vacío → sin motivo; desconocido → «Google lo rechazó»', () => {
    expect(motivoSubida('')).toBe('')
    expect(motivoSubida('otro')).toBe('Google lo rechazó')
  })
})

describe('segundaLinea (decisión 6)', () => {
  it('subido: «Turno 214 · 3,2 MB» sin dato', () => {
    expect(segundaLinea(fila(), AHORA)).toEqual({ texto: 'Turno 214 · 3,2 MB', motivo: '' })
  })

  it('subiendo: sin dato', () => {
    expect(segundaLinea(fila({ subida: subida('SUBIENDO', { ultimoError: 'sin_red' }) }), AHORA)).toEqual({ texto: 'Turno 214 · 3,2 MB', motivo: '' })
  })

  it('pendiente con próximo intento a futuro: «vuelve a probar 21:52» (hora de Buenos Aires)', () => {
    const b = fila({ turnoId: 213, subida: subida('PENDIENTE', { ultimoError: 'sin_red', intentos: 1, proximoIntento: '2026-12-15T00:52:00Z' }) })
    expect(segundaLinea(b, AHORA)).toEqual({ texto: 'Turno 213 · 3,2 MB · vuelve a probar 21:52', motivo: '' })
  })

  it('pendiente con próximo intento ya pasado o sin él: sin dato', () => {
    const pasado = fila({ subida: subida('PENDIENTE', { proximoIntento: '2026-12-15T00:40:00Z' }) })
    expect(segundaLinea(pasado, AHORA).texto).toBe('Turno 214 · 3,2 MB')
    expect(segundaLinea(fila({ subida: subida('PENDIENTE') }), AHORA).texto).toBe('Turno 214 · 3,2 MB')
  })

  it.each([
    ['drive_lleno', 'Drive lleno'],
    ['archivo_faltante', 'Falta el archivo en esta PC'],
    ['rechazado', 'Google lo rechazó'],
  ])('falló con %s: motivo aparte (va en rojo oscuro)', (codigo, motivo) => {
    const b = fila({ turnoId: 212, tamanoBytes: 3_250_586, subida: subida('ERROR', { ultimoError: codigo }) })
    expect(segundaLinea(b, AHORA)).toEqual({ texto: 'Turno 212 · 3,1 MB', motivo })
  })

  it('solo en esta PC: «Turno N · tamaño»', () => {
    expect(segundaLinea(fila({ subida: null }), AHORA)).toEqual({ texto: 'Turno 214 · 3,2 MB', motivo: '' })
  })

  it('FALLIDO: «Turno 210 · No se pudo crear»', () => {
    expect(segundaLinea(fila({ turnoId: 210, estado: 'FALLIDO', tamanoBytes: 0, subida: null }), AHORA)).toEqual({
      texto: 'Turno 210 · No se pudo crear',
      motivo: '',
    })
  })

  it('SIN_FRASE: solo «Turno N», sin motivo', () => {
    expect(segundaLinea(fila({ estado: 'SIN_FRASE', tamanoBytes: 0, subida: null }), AHORA)).toEqual({ texto: 'Turno 214', motivo: '' })
  })
})

describe('formatos', () => {
  it('fecha y hora de la fila en Buenos Aires: 14/12 21:40', () => {
    expect(fechaHoraFila(CREADO_EN)).toBe('14/12 21:40')
  })

  it.each([
    [3_355_443, '3,2 MB'],
    [3_250_586, '3,1 MB'],
    [1_048_576, '1,0 MB'],
    [12_000, '0,1 MB'],
    [0, '0,1 MB'],
    [15_728_640, '15,0 MB'],
  ])('%i bytes → %s', (bytes, texto) => {
    expect(tamanoMB(bytes)).toBe(texto)
  })

  it('URL sin https://www.', () => {
    expect(urlSinWww('https://www.google.com/device')).toBe('google.com/device')
    expect(urlSinWww('https://google.com/device')).toBe('google.com/device')
    expect(urlSinWww('http://www.google.com/device/')).toBe('google.com/device')
  })
})

describe('conexión en curso', () => {
  const conexion: ConexionDrive = { codigoUsuario: 'WDJB-MJHT', urlVerificacion: 'https://www.google.com/device', venceEn: '2026-12-15T01:10:00Z' }

  it('«Vence 22:10» desde vence_en', () => {
    expect(venceTexto(conexion)).toBe('Vence 22:10')
  })

  it('vencido desde la hora de vence_en', () => {
    expect(vencido(conexion, new Date('2026-12-15T01:09:59Z'))).toBe(false)
    expect(vencido(conexion, new Date('2026-12-15T01:10:00Z'))).toBe(true)
  })

  it('sondea solo con un código vigente', () => {
    expect(debeSondearDrive(conexion, AHORA)).toBe(true)
    expect(debeSondearDrive(conexion, new Date('2026-12-15T01:11:00Z'))).toBe(false)
    expect(debeSondearDrive(null, AHORA)).toBe(false)
  })
})

describe('debeSondearLista', () => {
  it('sí con alguna fila PENDIENTE o SUBIENDO', () => {
    expect(debeSondearLista([fila(), fila({ subida: subida('PENDIENTE') })])).toBe(true)
    expect(debeSondearLista([fila({ subida: subida('SUBIENDO') })])).toBe(true)
  })

  it('no con todo subido, fallado, sin subida o vacía', () => {
    expect(debeSondearLista([fila(), fila({ subida: subida('ERROR') }), fila({ subida: null }), fila({ estado: 'FALLIDO', subida: null })])).toBe(false)
    expect(debeSondearLista([])).toBe(false)
  })
})

describe('tarjetaDrive', () => {
  it('DESCONECTADA: insignia neutra, sin subtítulo', () => {
    expect(tarjetaDrive('DESCONECTADA')).toEqual({ insignia: { tono: 'neutra', texto: 'Desconectada' }, subtitulo: '' })
  })
  it('CONECTADA: «✓ Conectada» y «Carpeta POS Backups»', () => {
    expect(tarjetaDrive('CONECTADA')).toEqual({ insignia: { tono: 'exito', texto: '✓ Conectada' }, subtitulo: 'Carpeta POS Backups' })
  })
  it('REAUTORIZAR: «! Hay que volver a conectar»', () => {
    expect(tarjetaDrive('REAUTORIZAR')).toEqual({ insignia: { tono: 'aviso', texto: '! Hay que volver a conectar' }, subtitulo: '' })
  })
})

describe('partirAviso (aviso de una línea: la primera oración en negrita)', () => {
  it('separa la primera oración', () => {
    expect(partirAviso('No hay internet. Probá de nuevo.')).toEqual({ negrita: 'No hay internet.', resto: 'Probá de nuevo.' })
    expect(partirAviso('Google no responde. Probá más tarde.')).toEqual({ negrita: 'Google no responde.', resto: 'Probá más tarde.' })
  })
  it('una sola oración: toda en negrita', () => {
    expect(partirAviso('Revisá los datos.')).toEqual({ negrita: 'Revisá los datos.', resto: '' })
  })
})

describe('textoErrorConectar (revisión F4: sin jerga)', () => {
  it('datos_invalidos: «Pegá el ID y el secreto de cliente de Google.» (nunca client_id / client_secret)', () => {
    const t = textoErrorConectar(new ErrorApi('datos_invalidos', 'Pegá el client_id y el client_secret de Google.', 400))
    expect(t).toBe('Pegá el ID y el secreto de cliente de Google.')
    expect(t).not.toMatch(/client_/)
  })
  it.each([
    ['cliente_rechazado', 'Google no aceptó esos datos. Revisalos.', 400],
    ['sin_internet', 'No hay internet. Probá de nuevo.', 503],
    ['limite', 'Google pide esperar un rato. Probá más tarde.', 429],
    ['google_no_responde', 'Google no responde. Probá más tarde.', 502],
  ] as const)('%s: el texto del contrato', (codigo, mensaje, estado) => {
    expect(textoErrorConectar(new ErrorApi(codigo, mensaje, estado))).toBe(mensaje)
  })
  it('un error que no es de la API: el genérico', () => {
    expect(textoErrorConectar(new Error('x'))).toBe('Algo falló. Probá de nuevo.')
  })
  it('esErrorDeDatos: solo cliente_rechazado y datos_invalidos', () => {
    expect(esErrorDeDatos(new ErrorApi('cliente_rechazado', 'm', 400))).toBe(true)
    expect(esErrorDeDatos(new ErrorApi('datos_invalidos', 'm', 400))).toBe(true)
    expect(esErrorDeDatos(new ErrorApi('sin_internet', 'm', 503))).toBe(false)
    expect(esErrorDeDatos(new Error('x'))).toBe(false)
  })
})

// Auditoría 2026-12-26, U-082: «Hacer una copia ahora» sin contraseña abre «Cargar contraseña».
describe('faltaContrasena', () => {
  it('solo el código falta_frase del backend', () => {
    expect(faltaContrasena(new ErrorApi('falta_frase', 'Primero cargá la contraseña.', 409))).toBe(true)
    expect(faltaContrasena(new ErrorApi('copia_en_curso', 'Ya se está haciendo.', 409))).toBe(false)
    expect(faltaContrasena(new Error('falta_frase'))).toBe(false)
  })
})
