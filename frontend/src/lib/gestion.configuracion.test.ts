// RN-21, RF-32, T-PC4-02 tanda 4: qué secciones de Configuración ve cada rol.
//
// Contrato (frontend/src/lib/gestion.ts):
//   SeccionConfiguracion suma 'usuarios' (texto «Usuarios», entre 'pin' y 'cuentas-de-cobro').
//   export function seccionesConfiguracionPara(op: Operador | null): readonly { id; texto }[]
//     Dueño verificado: las 17. Dueño sin verificar y sin cargar (null): sin 'usuarios'. Cajero: sin 'usuarios',
//     'facturacion' ni 'tope-anual'.
//   export function seccionConfiguracionPermitida(partes: readonly string[], op: Operador | null): SeccionConfiguracion
//     Como seccionConfiguracionDe, pero una sección que el rol no ve cae en 'comercio'.
import { describe, expect, it } from 'vitest'
import { SECCIONES_CONFIGURACION, seccionConfiguracionPermitida, seccionesConfiguracionPara } from './gestion'
import type { Operador } from './operador'

const DUENO_VERIFICADO: Operador = { usuarioId: 1, nombre: 'Dueño', rol: 'DUENO', duenoVerificado: true }
const DUENO: Operador = { ...DUENO_VERIFICADO, duenoVerificado: false }
const CAJERO: Operador = { usuarioId: 2, nombre: 'Ana', rol: 'CAJERO', duenoVerificado: false }

const ids = (op: Operador | null) => seccionesConfiguracionPara(op).map((s) => s.id)

describe('seccionesConfiguracionPara', () => {
  // T-AND1-01, RF-23: «Dispositivos» entra entre «Usuarios y PIN» y «Copias de seguridad».
  it('«Usuarios y PIN» va después de «Facturación y tope», y «Dispositivos» después', () => {
    const i = SECCIONES_CONFIGURACION.findIndex((s) => s.id === 'usuarios')
    expect(SECCIONES_CONFIGURACION[i].texto).toBe('Usuarios y PIN')
    expect(SECCIONES_CONFIGURACION[i - 1].id).toBe('facturacion')
    expect(SECCIONES_CONFIGURACION[i + 1]).toMatchObject({ id: 'dispositivos', texto: 'Dispositivos' })
    expect(SECCIONES_CONFIGURACION[i + 2].id).toBe('backup')
    expect(SECCIONES_CONFIGURACION).toHaveLength(10)
  })

  it('Dueño verificado: las 14', () => {
    expect(seccionesConfiguracionPara(DUENO_VERIFICADO)).toEqual(SECCIONES_CONFIGURACION)
  })

  // Visual completa, punto 88: la puerta se ve; el PIN lo pide la pantalla al entrar.
  it('Dueño sin verificar: también «Usuarios y PIN»', () => {
    expect(seccionesConfiguracionPara(DUENO)).toEqual(SECCIONES_CONFIGURACION)
    expect(seccionConfiguracionPermitida(['usuarios'], DUENO)).toBe('usuarios')
  })

  it('sin cargar: todas menos Usuarios', () => {
    expect(ids(null)).toEqual(SECCIONES_CONFIGURACION.filter((s) => s.id !== 'usuarios').map((s) => s.id))
  })

  it('Cajero: sin Usuarios, Facturación ni Dispositivos', () => {
    const v = ids(CAJERO)
    for (const s of ['usuarios', 'facturacion', 'dispositivos']) expect(v).not.toContain(s)
    expect(v).toEqual(SECCIONES_CONFIGURACION.map((s) => s.id).filter((s) => !['usuarios', 'facturacion', 'dispositivos'].includes(s)))
    expect(v).toHaveLength(7)
  })
})

describe('seccionConfiguracionPermitida', () => {
  it('una sección vedada o desconocida entra por Comercio', () => {
    expect(seccionConfiguracionPermitida(['facturacion'], CAJERO)).toBe('comercio')
    expect(seccionConfiguracionPermitida(['usuarios'], CAJERO)).toBe('comercio')
    expect(seccionConfiguracionPermitida(['dispositivos'], CAJERO)).toBe('comercio')
    expect(seccionConfiguracionPermitida(['pin'], CAJERO)).toBe('comercio')
    expect(seccionConfiguracionPermitida(['no-existe'], DUENO_VERIFICADO)).toBe('comercio')
  })
  it('el enlace viejo «opciones» entra por Caja y teclas, también para el Cajero', () => {
    expect(seccionConfiguracionPermitida(['opciones'], CAJERO)).toBe('caja-y-teclas')
    expect(seccionConfiguracionPermitida(['precios-y-stock'], CAJERO)).toBe('fiado')
  })
  it('las secciones nuevas las ve también el Cajero (lo que veía en Opciones)', () => {
    for (const s of ['fiado', 'asistente-e-ia', 'diagnostico']) expect(ids(CAJERO)).toContain(s)
  })
  it('una permitida se respeta', () => {
    expect(seccionConfiguracionPermitida(['usuarios'], DUENO_VERIFICADO)).toBe('usuarios')
    expect(seccionConfiguracionPermitida(['backup'], CAJERO)).toBe('backup')
    expect(seccionConfiguracionPermitida([], CAJERO)).toBe('comercio')
  })
})
