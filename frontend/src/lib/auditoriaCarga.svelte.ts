// Carga de la pantalla Auditoría (T-PC6-06): filtros, primera página, «Ver más» y errores, con vigencia
// (una respuesta vieja nunca pisa la nueva). Sin DOM: el componente solo dibuja este estado.
import { ErrorApi } from './api'
import type { ClienteAuditoria, EntradaAuditoria, FiltrosAuditoria } from './auditoriaApi'
import { LIMITE_PAGINA, MENSAJE_ERROR_AUDITORIA, agregarPagina, periodoInicial } from './auditoriaVista'
import { periodoCompleto } from './fecha'
import { crearVigencia } from './vigencia'

export type EstadoAuditoria = 'cargando' | 'listo' | 'error' | 'sinPermiso'

export interface OpcionesCarga {
  limite?: number
  /** Para fijar «hoy» en pruebas. */
  ahora?: Date
}

function esSinPermiso(e: unknown): boolean {
  return e instanceof ErrorApi && e.estado === 403 && e.codigo === 'sin_permiso'
}

export function crearCargaAuditoria(cliente: ClienteAuditoria, opciones: OpcionesCarga = {}) {
  const limite = opciones.limite ?? LIMITE_PAGINA
  const vigencia = crearVigencia()
  const ini = periodoInicial(opciones.ahora)

  const filtros = $state({ desde: ini.desde, hasta: ini.hasta, accion: '', usuarioId: '' })
  const v = $state<{
    estado: EstadoAuditoria
    entradas: EntradaAuditoria[]
    siguiente: number | null
    mensaje: string
    /** 400 del rango (fechas): bajo los chips; la lista anterior queda. */
    errorRango: string
    masCargando: boolean
    errorMas: string
    catalogo: FiltrosAuditoria | null
    total: number | null
  }>({ total: null,  estado: 'cargando', entradas: [], siguiente: null, mensaje: '', errorRango: '', masCargando: false, errorMas: '', catalogo: null })

  function consulta(antesDe?: number) {
    return {
      desde: filtros.desde,
      hasta: filtros.hasta,
      limite,
      ...(filtros.accion !== '' ? { accion: filtros.accion } : {}),
      ...(filtros.usuarioId !== '' ? { usuarioId: Number(filtros.usuarioId) } : {}),
      ...(antesDe !== undefined ? { antesDe } : {}),
    }
  }

  /** Primera página con los filtros de ahora; invalida lo que esté en vuelo. */
  async function recargar(): Promise<void> {
    if (!periodoCompleto(filtros.desde, filtros.hasta)) return
    const t = vigencia.nueva()
    v.masCargando = false
    v.errorMas = ''
    if (v.estado !== 'listo') v.estado = 'cargando'
    try {
      const p = await cliente.listar(consulta())
      if (!vigencia.esVigente(t)) return
      v.entradas = p.entradas
      v.siguiente = p.siguienteAntesDe
      v.total = p.total ?? null
      v.errorRango = ''
      v.mensaje = ''
      v.estado = 'listo'
    } catch (e) {
      if (!vigencia.esVigente(t)) return
      if (esSinPermiso(e)) {
        v.estado = 'sinPermiso'
        v.mensaje = (e as ErrorApi).message
      } else if (e instanceof ErrorApi && e.estado === 400) {
        v.errorRango = e.message
        if (v.estado !== 'listo') v.estado = 'listo'
      } else {
        v.estado = 'error'
        v.mensaje = MENSAJE_ERROR_AUDITORIA
      }
    }
  }

  /** Siguiente página, agregada sin repetir; un error no borra lo ya cargado. */
  async function verMas(): Promise<void> {
    if (v.siguiente === null || v.masCargando || v.estado !== 'listo') return
    const t = vigencia.nueva()
    v.masCargando = true
    v.errorMas = ''
    try {
      const p = await cliente.listar(consulta(v.siguiente))
      if (!vigencia.esVigente(t)) return
      v.entradas = agregarPagina(v.entradas, p.entradas)
      v.siguiente = p.siguienteAntesDe
    } catch (e) {
      if (!vigencia.esVigente(t)) return
      v.errorMas = e instanceof ErrorApi ? e.message : MENSAJE_ERROR_AUDITORIA
    } finally {
      if (vigencia.esVigente(t)) v.masCargando = false
    }
  }

  async function cargarCatalogo(): Promise<void> {
    try {
      v.catalogo = await cliente.filtros()
    } catch (e) {
      if (esSinPermiso(e)) {
        v.estado = 'sinPermiso'
        v.mensaje = (e as ErrorApi).message
      }
      // Cualquier otro fallo: los desplegables quedan en Todas / Todos y «Reintentar» lo vuelve a pedir.
    }
  }

  /** Arranque y «Reintentar»: catálogo (si falta) y primera página. */
  async function iniciar(): Promise<void> {
    await Promise.all([v.catalogo === null ? cargarCatalogo() : Promise.resolve(), recargar()])
  }

  function cerrar(): void {
    vigencia.invalidar()
  }

  return { filtros, vista: v, iniciar, recargar, verMas, cerrar }
}

export type CargaAuditoria = ReturnType<typeof crearCargaAuditoria>
