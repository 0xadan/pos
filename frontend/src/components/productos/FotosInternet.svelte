<script lang="ts">
  // «Buscar fotos» (#/productos/fotos; RF-12, RF-56, ADR 0135; solo el Dueño): el servidor busca de fondo la foto de los
  // productos que no tienen y acá se revisan de a 12. Todas vienen marcadas: se desmarca la que está mal y «Guardar» pone
  // las marcadas y descarta las otras. Con más de una foto encontrada se elige cuál.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { nombreFuente } from '../../lib/ean'
  import { crearClienteFotos } from '../../lib/fotosApi'
  import { crearClienteFotosInternet, type BusquedaFotos, type FotoPorRevisar } from '../../lib/fotosInternetApi'
  import { hrefGestion } from '../../lib/gestion'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'

  const TANDA = 12
  const SEGUIR_CADA_MS = 3000

  const fotos = crearClienteFotos(api)
  const internet = crearClienteFotosInternet(api)

  interface Tarjeta extends FotoPorRevisar {
    sirve: boolean
    elegida: number
    rota: boolean
  }

  let estado = $state<BusquedaFotos | null>(null)
  let tarjetas = $state<Tarjeta[]>([])
  let guardando = $state(false)
  let pidiendo = false
  let error = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  /** Las que no cargaron se saltean en esta visita, para no trabar la fila. */
  let salteados: number[] = []

  const marcadas = $derived(tarjetas.filter((t) => t.sirve && !t.rota).length)
  const num = (n: number): string => n.toLocaleString('es-AR')

  function mensaje(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function traerTanda(): Promise<void> {
    if (pidiendo || guardando || tarjetas.length > 0) return
    pidiendo = true
    try {
      const filas = await internet.porRevisar(Math.min(TANDA + salteados.length, 60))
      tarjetas = filas
        .filter((f) => !salteados.includes(f.productoId))
        .slice(0, TANDA)
        .map((f) => ({ ...f, sirve: true, elegida: 0, rota: false }))
    } finally {
      pidiendo = false
    }
  }

  async function actualizar(pedido: () => Promise<BusquedaFotos> = internet.estado): Promise<void> {
    try {
      estado = await pedido()
      if (estado.porRevisar > 0) await traerTanda()
      error = null
    } catch (e) {
      error = mensaje(e)
    }
  }

  async function guardar(): Promise<void> {
    if (guardando) return
    guardando = true
    aviso = error = null
    let listas = 0
    try {
      for (const t of [...tarjetas]) {
        if (t.rota) salteados.push(t.productoId)
        else if (t.sirve) {
          const o = t.opciones[t.elegida]
          await fotos.usarSugerida(t.productoId, o.codigo, o.fuente)
          listas++
        } else await internet.descartar(t.productoId)
        tarjetas = tarjetas.filter((x) => x.productoId !== t.productoId)
      }
    } catch (e) {
      error = `${mensaje(e)} Las que quedan abajo no se guardaron.`
    } finally {
      guardando = false
    }
    if (listas > 0) aviso = listas === 1 ? 'Se guardó 1 foto.' : `Se guardaron ${num(listas)} fotos.`
    if (error === null) await actualizar()
  }

  onMount(() => {
    void actualizar()
    const t = setInterval(() => {
      if (estado?.buscando && !guardando) void actualizar()
    }, SEGUIR_CADA_MS)
    return () => clearInterval(t)
  })
</script>

<section class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie text-texto" aria-label="Fotos de internet" data-testid="fotos-internet">
  <header class="flex shrink-0 flex-wrap items-center gap-3 border-b border-linea p-3">
    <Boton href={hrefGestion('productos')}>Volver a la lista</Boton>
    <div class="min-w-0 flex-1" role="status" data-testid="fotos-estado">
      {#if estado?.buscando}
        <b>Buscando fotos: {num(estado.revisados)} de {num(estado.total)}</b>
        <progress class="mt-1 block h-1.5 w-full max-w-100 accent-azul" value={estado.revisados} max={estado.total} aria-label="Avance"></progress>
      {:else if estado !== null}
        <b>{estado.porRevisar === 1 ? '1 foto para revisar' : `${num(estado.porRevisar)} fotos para revisar`}</b>
        {#if estado.sinBuscar > 0}<span class="block text-detalle text-tinta-suave">{estado.sinBuscar === 1 ? 'Falta buscar 1 producto.' : `Falta buscar ${num(estado.sinBuscar)} productos.`}</span>{/if}
      {/if}
    </div>
    {#if estado?.buscando}
      <Boton data-testid="fotos-detener" onclick={() => void actualizar(internet.detener)}>Detener</Boton>
    {:else if estado !== null && estado.sinBuscar > 0}
      <Boton variante={tarjetas.length === 0 ? 'principal' : 'secundario'} icono="buscar" data-testid="fotos-buscar" onclick={() => void actualizar(internet.buscar)}>Buscar fotos que faltan</Boton>
    {/if}
  </header>

  {#if error}<Aviso tipo="error" titulo={error} rol="alert" class="m-3 mb-0" />{/if}
  {#if estado?.sinConexion && !estado.buscando}<Aviso tipo="sin-internet" titulo="La búsqueda se cortó: no hay respuesta de internet." texto="Lo encontrado no se pierde. Probá de nuevo más tarde." class="m-3 mb-0" />{/if}
  {#if aviso}<Aviso tipo="listo" texto={aviso} class="m-3 mb-0" onCerrar={() => (aviso = null)} />{/if}

  <div class="min-h-0 flex-1 overflow-y-auto p-3">
    {#if tarjetas.length > 0}
      <ul class="m-0 grid list-none grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3 p-0">
        {#each tarjetas as t (t.productoId)}
          <li class="flex flex-col gap-2 rounded-control border p-2.5 {t.sirve && !t.rota ? 'border-azul' : 'border-linea opacity-60'}" data-testid="foto-por-revisar">
            <b class="line-clamp-2 min-h-[2lh] text-control">{t.nombre}</b>
            <div class="flex h-44 items-center justify-center overflow-hidden rounded-control bg-white">
              {#if t.rota}
                <span class="text-detalle text-tinta-suave">No se pudo cargar.</span>
              {:else}
                <img class="size-full object-contain" src={t.opciones[t.elegida].url} alt="Foto encontrada para {t.nombre}" draggable="false" onerror={() => (t.rota = true)} />
              {/if}
            </div>
            <div class="flex flex-wrap gap-1.5" role="group" aria-label="Fotos encontradas">
              {#each t.opciones as o, i (o.url)}
                <Boton tamano="renglon" aria-pressed={t.elegida === i} class={t.elegida === i ? 'border-azul bg-azul-claro' : ''} disabled={guardando} onclick={() => { t.elegida = i; t.rota = false; t.sirve = true }}>{nombreFuente(o.fuente)}</Boton>
              {/each}
            </div>
            <Casilla bind:checked={t.sirve} disabled={guardando || t.rota}>Usar esta foto</Casilla>
          </li>
        {/each}
      </ul>
    {:else if estado?.buscando}
      <EstadoVacio icono="buscar" titulo="Buscando…" texto="Las fotos aparecen acá a medida que se encuentran. Podés seguir usando el sistema." />
    {:else if estado !== null && estado.sinBuscar > 0}
      <EstadoVacio icono="imagen" titulo="Buscá las fotos que faltan" texto="Se buscan por código de barras, primero las de lo que más vendés. Después elegís cuáles guardar." />
    {:else if estado !== null}
      <EstadoVacio icono="imagen" titulo="No hay fotos para revisar" texto="A los productos que siguen sin foto se la podés cargar desde su ficha." />
    {/if}
  </div>

  {#if tarjetas.length > 0}
    <footer class="flex shrink-0 items-center justify-between gap-3 border-t border-linea p-3">
      <span class="text-detalle text-tinta-suave">Desmarcá las que estén mal: no se vuelven a mostrar.</span>
      <Boton variante="principal" icono="listo" disabled={guardando} data-testid="fotos-guardar" onclick={() => void guardar()}>
        {guardando ? 'Guardando…' : marcadas === 0 ? 'Descartar todas' : marcadas === 1 ? 'Guardar 1 foto' : `Guardar ${marcadas} fotos`}
      </Boton>
    </footer>
  {/if}
</section>
