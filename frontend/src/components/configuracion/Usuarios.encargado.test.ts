// RF-26, RF-99, RN-30, RN-21 (T-AND1-04): «Usuarios y PIN» con el Encargado y la vista simple (láminas
// propuestas-2026-12-30-encargado). HTML del servidor (svelte/server); los clics van en e2e/usuarios.spec.ts.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { UsuarioLista } from '../../lib/operadorApi'
import Usuarios from './Usuarios.svelte'
import UsuarioAlta from './UsuarioAlta.svelte'
import UsuarioVistaSimple from './UsuarioVistaSimple.svelte'

const texto = (h: string) => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

const DUENO: UsuarioLista = { id: 1, nombre: 'Carlos', rol: 'DUENO', bloqueadoHasta: null }
const ANA: UsuarioLista = { id: 2, nombre: 'Ana', rol: 'CAJERO', bloqueadoHasta: null }
const MARTA: UsuarioLista = { id: 3, nombre: 'Marta', rol: 'ENCARGADO', bloqueadoHasta: null, vistaSimple: true }
const MARCOS: UsuarioLista = { id: 4, nombre: 'Marcos', rol: 'CAJERO', bloqueadoHasta: null, activo: false }

const pantalla = (usuarios: UsuarioLista[]) =>
  render(Usuarios, {
    props: { usuarios, error: false, reintentar: () => {}, recargar: async () => {}, pedirPin: async () => false, abrirAlta: () => {}, abrirCambioPin: () => {}, abrirBaja: () => {}, abrirVistaSimple: () => {} },
  }).body

describe('Usuarios: el Encargado', () => {
  it('la fila dice «Encargado» y se da de baja como un cajero', () => {
    const h = pantalla([DUENO, MARTA])
    expect(texto(h)).toContain('Marta Encargado Activo')
    expect(h).toContain('usuario-dar-de-baja-3')
  })

  it('con un encargado elegido la derecha muestra lo que puede, sin tildes de permisos', () => {
    const t = texto(pantalla([DUENO, MARTA]))
    expect(t).toContain('Igual para todos los encargados')
    expect(t).toContain('Marta usa solo el celular.')
    expect(t).toContain('No aparece al cambiar de operador en la caja y su PIN no sirve acá.')
    expect(t).toContain('Armar ofertas y pedidos, en borrador')
    expect(t).toContain('Activar una oferta o mandar un pedido')
    expect(t).toContain('Un encargado no tiene permisos para prender o apagar.')
    expect(t).not.toContain('Permisos de Marta')
    expect(t).not.toContain('Igual para todos los cajeros')
  })

  it('con un cajero elegido la derecha queda como hoy', () => {
    const t = texto(pantalla([DUENO, ANA, MARTA]))
    expect(t).toContain('Permisos de Ana')
    expect(t).toContain('Igual para todos los cajeros')
    expect(t).not.toContain('Igual para todos los encargados')
  })
})

describe('Usuarios: vista simple del celular', () => {
  it('una llave por persona activa, también el Dueño; la de baja no aparece', () => {
    const h = pantalla([DUENO, ANA, MARTA, MARCOS])
    expect(texto(h)).toContain('Vista simple del celular')
    const llaves = [...h.matchAll(/<button[^>]*role="switch"[^>]*aria-label="(Vista simple de [^"]+)"[^>]*>/g)].map((m) => m[1])
    expect(llaves).toEqual(['Vista simple de Carlos', 'Vista simple de Ana', 'Vista simple de Marta'])
    expect(h).toMatch(/aria-checked="true"[^>]*aria-label="Vista simple de Marta"/)
    expect(h).toMatch(/aria-checked="false"[^>]*aria-label="Vista simple de Ana"/)
    expect(texto(h)).toContain('Marta · Prendido')
    expect(texto(h)).toContain('No cambia lo que cada uno puede hacer.')
  })

  const ventana = (usuario: UsuarioLista) => texto(render(UsuarioVistaSimple, { props: { cliente: {} as never, usuario, pedirPin: async () => false, alGuardar: async () => {}, onCerrar: () => {} } }).body)

  it('la ventana dice qué va a pasar al apagarla y al prenderla', () => {
    const apagar = ventana(MARTA)
    expect(apagar).toContain('Apagar la vista simple de Marta')
    expect(apagar).toContain('Marta va a ver la app del celular con el menú de siempre. Puede hacer lo mismo que ahora.')
    expect(apagar).toContain('Volver')
    const prender = ventana(ANA)
    expect(prender).toContain('Prender la vista simple de Ana')
    expect(prender).toContain('Ana va a ver botones y letra grandes. Puede hacer lo mismo que ahora.')
  })
})

describe('UsuarioAlta: qué es', () => {
  it('se elige entre Cajero (por defecto) y Encargado, sin el aviso de la vista simple', () => {
    const h = render(UsuarioAlta, { props: { cliente: {} as never, pedirPin: async () => false, alCrear: async () => {}, onCerrar: () => {} } }).body
    const t = texto(h)
    expect(t).toContain('Qué es')
    expect(t).toContain('Cajero Usa la caja y el celular.')
    expect(t).toContain('Encargado Usa solo el celular.')
    expect(t).not.toContain('Qué puede')
    expect(t).not.toContain('Entra con la vista simple prendida.')
    expect(h).toMatch(/<input[^>]*value="CAJERO"[^>]*checked|<input[^>]*checked[^>]*value="CAJERO"/)
  })
})
