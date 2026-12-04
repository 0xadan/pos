// Estado de la búsqueda A/M/B (RF-01, RF-27, RNF-01, RNF-03). Busca mientras
// se escribe con una espera corta (debounce) y descarta las respuestas viejas
// con un número de secuencia: en la PC del local (HDD, CPU de entrada) una
// respuesta de "yer" puede llegar después de la de "yerba". Enter (elegir)
// no espera el debounce: hace ya la búsqueda pendiente o espera la que está
// en vuelo. Importar este módulo no dispara pedidos HTTP. Plan T-PC1-13.
// Revisión F4: si el cajero movió la selección sobre filas viejas (con una
// búsqueda pendiente o en vuelo), elegir() no agrega otra fila; si el texto
// vuelve a ser el de los resultados vigentes (el lector restauró el campo),
// se conservan las filas y la selección; con la búsqueda en error, elegir()
// la relanza sin agregar.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
import { crearClienteBusqueda, type ClienteBusqueda, type FilaBusqueda, type TipoBusqueda } from '../lib/busqueda'
import { api } from './sesion.svelte'

export const ESPERA_BUSQUEDA_MS = 80

export interface EstadoBusquedaDatos {
  /** null = búsqueda cerrada. */
  tipo: TipoBusqueda | null
  texto: string
  resultados: FilaBusqueda[]
  /** Índice resaltado; -1 si no hay resultados. */
  seleccion: number
  hayMas: boolean
  /** Hay una búsqueda pendiente (debounce) o en vuelo. */
  cargando: boolean
  /** Llegó la respuesta del texto actual (para «No hay resultados»). */
  buscado: boolean
  error: string | null
}

export interface EstadoBusqueda {
  readonly estado: EstadoBusquedaDatos
  abrir(tipo: TipoBusqueda): void
  cerrar(): void
  escribir(texto: string): void
  anterior(): void
  siguiente(): void
  seleccionar(indice: number): void
  elegir(): Promise<FilaBusqueda | null>
}

function mensajeError(e: unknown): string {
  if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
  return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
}

export function crearEstadoBusqueda(cliente: Pick<ClienteBusqueda, 'buscar'>): EstadoBusqueda {
  const estado = $state<EstadoBusquedaDatos>({
    tipo: null,
    texto: '',
    resultados: [],
    seleccion: -1,
    hayMas: false,
    cargando: false,
    buscado: false,
    error: null,
  })

  // Cada cambio de texto, apertura o cierre invalida lo anterior.
  let secuencia = 0
  let espera: ReturnType<typeof setTimeout> | null = null
  let vuelo: { secuencia: number; promesa: Promise<void> } | null = null
  // Texto (recortado) y tipo de los resultados que se ven; null si no hay.
  let vigente: { tipo: TipoBusqueda; texto: string } | null = null
  // La selección se movió mientras las filas eran viejas.
  let movidaSobreViejas = false

  function cancelarEspera(): void {
    if (espera !== null) {
      clearTimeout(espera)
      espera = null
    }
  }

  function vaciar(): void {
    vigente = null
    movidaSobreViejas = false
    estado.resultados = []
    estado.seleccion = -1
    estado.hayMas = false
    estado.cargando = false
    estado.buscado = false
    estado.error = null
  }

  /** Hace la búsqueda del texto actual ya; devuelve su promesa (null si no hay nada que buscar). */
  function lanzar(): Promise<void> | null {
    cancelarEspera()
    const tipo = estado.tipo
    const texto = estado.texto.trim()
    if (tipo === null || texto === '') return null
    const mia = secuencia
    const promesa = (async () => {
      try {
        const r = await cliente.buscar(tipo, texto)
        if (mia !== secuencia) return
        vigente = { tipo, texto }
        movidaSobreViejas = false
        estado.resultados = r.resultados
        estado.hayMas = r.hayMas
        estado.seleccion = r.resultados.length > 0 ? 0 : -1
        estado.error = null
      } catch (e) {
        if (mia !== secuencia) return
        vigente = null
        movidaSobreViejas = false
        estado.resultados = []
        estado.hayMas = false
        estado.seleccion = -1
        estado.error = mensajeError(e)
      } finally {
        if (mia === secuencia) {
          estado.cargando = false
          estado.buscado = true
        }
      }
    })()
    const este = { secuencia: mia, promesa }
    vuelo = este
    // Terminado, ya no está en vuelo (Enter con error relanza; revisión F4).
    void promesa.then(() => {
      if (vuelo === este) vuelo = null
    })
    return promesa
  }

  function moverA(indice: number): void {
    if (indice === estado.seleccion) return
    if (estado.cargando) movidaSobreViejas = true
    estado.seleccion = indice
  }

  function reiniciar(tipo: TipoBusqueda | null): void {
    secuencia++
    cancelarEspera()
    vuelo = null
    estado.tipo = tipo
    estado.texto = ''
    vaciar()
  }

  return {
    get estado() {
      return estado
    },

    abrir(tipo) {
      reiniciar(tipo)
    },

    cerrar() {
      reiniciar(null)
    },

    escribir(texto) {
      secuencia++
      cancelarEspera()
      vuelo = null
      estado.texto = texto
      if (texto.trim() === '' || estado.tipo === null) {
        vaciar()
        return
      }
      // Volvió al texto de las filas que se ven (p. ej. el lector restauró el
      // campo): se quedan las filas y la selección, sin pedir de nuevo.
      if (vigente !== null && vigente.tipo === estado.tipo && vigente.texto === texto.trim() && estado.error === null) {
        movidaSobreViejas = false
        estado.cargando = false
        estado.buscado = true
        return
      }
      estado.cargando = true
      estado.buscado = false
      espera = setTimeout(() => void lanzar(), ESPERA_BUSQUEDA_MS)
    },

    anterior() {
      if (estado.seleccion > 0) moverA(estado.seleccion - 1)
    },

    siguiente() {
      if (estado.seleccion >= 0 && estado.seleccion < estado.resultados.length - 1) moverA(estado.seleccion + 1)
    },

    seleccionar(indice) {
      if (!Number.isSafeInteger(indice) || indice < 0 || indice >= estado.resultados.length) return
      moverA(indice)
    },

    async elegir() {
      if (estado.tipo === null || estado.texto.trim() === '') return null
      const mia = secuencia
      // En error y sin nada pendiente: se relanza y no se agrega nada.
      if (estado.error !== null && espera === null && vuelo === null) {
        estado.cargando = true
        await lanzar()
        return null
      }
      // Se movió la selección sobre filas viejas: la fila que quede resaltada
      // al llegar la respuesta no es la que el cajero eligió.
      const movida = movidaSobreViejas
      if (espera !== null) void lanzar()
      if (vuelo !== null && vuelo.secuencia === mia) await vuelo.promesa
      // Si el texto cambió mientras se esperaba, no se elige a ciegas.
      if (mia !== secuencia || estado.error !== null) return null
      if (movida) return null
      return estado.resultados[estado.seleccion] ?? null
    },
  }
}

export const clienteBusqueda = crearClienteBusqueda(api)
export const busqueda = crearEstadoBusqueda(clienteBusqueda)
