<script lang="ts">
  // Lámina 04e «Cobros recibidos»: solo para mirar. Sin total: no suma la plata del día.
  import { cuandoVisible } from '../../lib/fechaAR'
  import type { CobroRecibido } from '../../lib/cobrosRecibidos'
  import { categoriaCobro } from '../../lib/cobrosRecibidosVista'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { cobrosDe, type FiltroCobros } from '../lib/cobrosCelular'
  import { plata } from '../lib/fichaCelular'

  let {
    cobros,
    filtro,
    franja,
    error = null,
    elegir = () => {},
    reintentar = undefined,
  }: {
    /** null mientras carga. */
    cobros: CobroRecibido[] | null
    filtro: FiltroCobros
    franja: 'conectado' | 'sin_red'
    error?: string | null
    elegir?: (f: FiltroCobros) => void
    reintentar?: () => void
  } = $props()

  const lista = $derived(cobrosDe(cobros ?? [], filtro))
  const aRevisar = $derived(cobrosDe(cobros ?? [], 'revisar').length)

  const SELLOS = {
    revisar: { clase: 'aten', icono: 'alerta', texto: 'A revisar' },
    facturados: { clase: 'listo', icono: 'ok', texto: 'Venta' },
    no_venta: { clase: 'apagado', icono: 'apagado', texto: 'No es venta' },
    en_tramite: { clase: 'apagado', icono: 'subir', texto: 'Facturando' },
  } as const
  const sello = (c: CobroRecibido) => {
    const s = SELLOS[categoriaCobro(c)]
    return s === SELLOS.facturados && c.pagoId === null ? { ...s, texto: 'Facturado' } : s
  }
  const cuando = (iso: string): string => cuandoVisible(new Date(iso)).replace(/^(Hoy|Ayer)/, (d) => d.toLowerCase())
</script>

<Barra titulo="Cobros recibidos" atras={() => (location.hash = '#/mas')} />
<Franja estado={franja} />
<main class="cuerpo">
  <div class="chips" role="group" aria-label="Filtro">
    <button type="button" class="chip" aria-pressed={filtro === 'hoy'} onclick={() => elegir('hoy')}>
      {#if filtro === 'hoy'}<Icono nombre="tilde" />{/if}Hoy
    </button>
    <button type="button" class="chip" aria-pressed={filtro === 'revisar'} onclick={() => elegir('revisar')}>
      {#if filtro === 'revisar'}<Icono nombre="tilde" />{/if}A revisar{aRevisar > 0 ? ` · ${aRevisar}` : ''}
    </button>
  </div>
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={reintentar}>Probar de nuevo</button>
  {:else if cobros === null}
    <Esqueleto />
  {:else if lista.length === 0}
    <p class="nota">{filtro === 'revisar' ? 'No hay cobros a revisar.' : 'Hoy no entró ningún cobro.'}</p>
  {:else}
    <div class="panel">
      {#each lista as c (c.id)}
        {@const s = sello(c)}
        <div class="renglon">
          <span class="t"><b>{plata(c.montoCentavos)}</b><small>{[c.nombrePagador, cuando(c.fechaPago)].filter(Boolean).join(' · ')}</small></span>
          <span class="sello {s.clase}"><Icono nombre={s.icono} />{s.texto}</span>
        </div>
      {/each}
    </div>
    <p class="chica">Se resuelven en la PC, en Cobros.</p>
  {/if}
</main>
