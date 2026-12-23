<script lang="ts">
  // Barra lateral de gestión (T-DIS-06 tanda 0; lienzo Productos/Configuracion, guía §2.1): 248 px, «Volver a la
  // caja» verde arriba, las pantallas en tres grupos con rótulo (propuesta 0055) con su contador (azul en Cobros recibidos, ámbar
  // en Facturación pendiente; con 0 no se ve) y, al pie, el indicador de conexión y «Sesión: Dueño». Solo
  // presentación: los números llegan por props (MarcoGestion los saca de los stores).
  import type { Snippet } from 'svelte'
  import { textoSesion } from '../../lib/operador'
  import { operador } from '../../stores/operador.svelte'
  import { gruposNavGestionPara, TEXTO_VOLVER_CAJA, textoContador, type ContadorNav, type PantallaGestion } from '../../lib/gestion'

  interface Props {
    activa: PantallaGestion
    contadores: Record<ContadorNav, number>
    /** Indicador de conexión (sobre «Sesión»). */
    pie?: Snippet
  }
  let { activa, contadores, pie }: Props = $props()

  // RN-21: el Cajero no ve «Compras»; la sesión sale de lib/operador (textoSesion).
  const grupos = $derived(gruposNavGestionPara(operador.estado.rol))
  // Sin cargar el operador (todavía) se ve la sesión por defecto.
  const sesion = $derived(operador.operador ? textoSesion(operador.operador) : 'Sesión: Dueño')

  // Íconos de trazo del dibujo Almacén (Productos.dc.html), 20 px; el texto siempre acompaña al ícono.
  const ICONOS: Record<string, string> = {
    hoy: 'M3 11l9-7 9 7v9h-6v-6H9v6H3z',
    productos: 'M3 7l9-4 9 4v10l-9 4-9-4zM3 7l9 4 9-4M12 11v10',
    ofertas: 'M3 12V3h9l9 9-9 9zM8 8m-1.5 0a1.5 1.5 0 1 0 3 0a1.5 1.5 0 1 0-3 0',
    etiquetas: 'M6 9V3h12v6M6 18H4a1 1 0 0 1-1-1v-6a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v6a1 1 0 0 1-1 1h-2M6 14h12v7H6z',
    clientes: 'M12 8m-4 0a4 4 0 1 0 8 0a4 4 0 1 0-8 0M4 21c0-4 3.5-7 8-7s8 3 8 7',
    compras: 'M2 6h12v11H2zM14 10h4l4 4v3h-8zM7 18m-2 0a2 2 0 1 0 4 0a2 2 0 1 0-4 0M17 18m-2 0a2 2 0 1 0 4 0a2 2 0 1 0-4 0',
    'cobros-recibidos': 'M4 6h16a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2zM12 12m-3 0a3 3 0 1 0 6 0a3 3 0 1 0-6 0',
    'facturacion-pendiente': 'M6 2h9l4 4v16H6zM9 11h7M9 15h7',
    conciliacion: 'M17 3l4 4-4 4M21 7H3M7 21l-4-4 4-4M3 17h18',
    informes: 'M4 20V10M10 20V4M16 20v-8M22 20H2',
    asistente: 'M21 12a8 8 0 0 1-11.6 7.1L3 21l1.9-5.4A8 8 0 1 1 21 12zM8 11h.01M12 11h.01M16 11h.01',
    configuracion: 'M4 7h10M18 7h2M4 17h2M10 17h10M16 7m-2 0a2 2 0 1 0 4 0a2 2 0 1 0-4 0M8 17m-2 0a2 2 0 1 0 4 0a2 2 0 1 0-4 0',
  }

  // Menú corto (lienzo 00f4, GestMenu): solo íconos, punto de aviso e inicial de la sesión; la elección queda en el equipo.
  const CLAVE_CORTO = 'pos.menuCorto'
  function leerCorto(): boolean {
    try {
      return window.localStorage.getItem(CLAVE_CORTO) === '1'
    } catch {
      return false
    }
  }
  let corto = $state(leerCorto())
  function alternar(): void {
    corto = !corto
    try {
      window.localStorage.setItem(CLAVE_CORTO, corto ? '1' : '0')
    } catch {
      // sin almacenamiento: queda solo en esta sesión
    }
  }
  const inicial = $derived(sesion.replace(/^Sesión:\s*/, '').trim().charAt(0).toUpperCase())
  const CLASE_PUNTO: Record<ContadorNav, string> = {
    cobros: 'bg-marca-claro',
    facturacion: 'bg-[#e8a33c]',
    ofertas: 'bg-[#e8a33c]',
    pagos: 'bg-[#e8a33c]',
  }

  const CLASE_CONTADOR: Record<ContadorNav, string> = {
    cobros: 'bg-superficie-2 text-marca',
    facturacion: 'bg-aviso-fondo text-aviso-texto',
    ofertas: 'bg-aviso-fondo text-aviso-texto',
    pagos: 'bg-aviso-fondo text-aviso-texto',
  }
</script>

<nav
  aria-label="Gestión"
  data-testid="barra-gestion"
  class="flex {corto ? 'w-[4.75em]' : 'w-[16em]'} shrink-0 flex-col gap-[0.25em] border-r border-marca bg-marca p-[0.75em]"
>
  <a
    href="#/"
    data-testid="volver-a-la-caja"
    title={TEXTO_VOLVER_CAJA}
    aria-label={corto ? TEXTO_VOLVER_CAJA : undefined}
    class="mb-[0.3em] flex h-[2.8235em] shrink-0 items-center {corto ? 'justify-center' : ''} gap-[0.625em] rounded-[0.75em] border-[1.5px] border-white/55 bg-transparent px-[0.75em] text-[1.0625em] font-bold text-white no-underline transition-colors duration-[120ms] hover:bg-marca-oscuro"
  >
    <svg class="size-[1.1765em] shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
      ><path d="M3 11h18v9H3zM6 11V5h8v6M17 11V8M15 8h4M7 15h2M11 15h2M15 15h2"></path></svg
    >{#if !corto}{TEXTO_VOLVER_CAJA}{/if}</a
  >
  <!-- Los ítems miden 44 px (RNF-10, mínimo táctil). Si no entran en alto, se desplaza solo esta lista: «Volver a la
       caja» y la sesión quedan fijas. -->
  <div data-testid="lista-gestion" class="flex min-h-0 flex-1 flex-col gap-[0.125em] overflow-y-auto">
  {#each grupos as grupo, i (grupo.id)}
  {#if corto}
    {#if i > 0}<div aria-hidden="true" class="mx-[0.625em] my-[0.5em] h-px shrink-0 bg-white/22"></div>{/if}
  {:else if !grupo.items.some((x) => x.id === 'hoy')}
  <!-- Con «Hoy» arriba (Dueño) el rótulo «Día a día» no va (lienzo 64be, GestMenu). -->
  <div
    data-testid="grupo-nav-{grupo.id}"
    class="shrink-0 px-[0.875em] pt-[0.375em] pb-[0.0625em] text-[0.8125em] leading-[1.2] font-bold tracking-[0.08em] text-marca-claro uppercase"
  >{grupo.rotulo}</div>
  {/if}
  {#each grupo.items as item (item.id)}
    {@const n = item.contador ? textoContador(contadores[item.contador]) : null}
    <a
      href={item.href}
      aria-current={item.id === activa ? 'page' : undefined}
      data-testid="nav-gestion-{item.id}"
      title={item.texto}
      aria-label={corto ? item.texto : undefined}
      class="g-nav relative flex min-h-[2.94em] shrink-0 items-center {corto ? 'justify-center' : 'px-[0.8em]'} gap-[0.6667em] rounded-[0.75em] text-[0.9375em] no-underline transition-colors duration-[120ms] {item.id === activa
        ? 'bg-superficie font-bold text-marca'
        : 'font-semibold text-white hover:bg-marca-oscuro'}"
    >
      <svg class="size-[1.25em] shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
        ><path d={ICONOS[item.id]}></path></svg
      >{#if !corto}<span class="min-w-0 flex-1 leading-[1.15]">{item.texto}</span>{/if}
      {#if item.contador && n !== null && corto}
        <span
          data-testid="contador-nav-{item.id}"
          aria-label="{n} pendientes"
          class="absolute top-[0.5em] right-[0.75em] size-[0.625em] rounded-full shadow-[0_0_0_2px_var(--color-marca)] {CLASE_PUNTO[item.contador]}"
        ></span>
      {:else if item.contador && n !== null}
        <span
          data-testid="contador-nav-{item.id}"
          class="shrink-0 rounded-full px-[0.6154em] py-[0.1538em] text-[0.8125em] font-bold tabular-nums {CLASE_CONTADOR[item.contador]}">{n}</span
        >
      {/if}
    </a>
  {/each}
  {/each}
  </div>
  {#if pie && !corto}<div class="flex shrink-0 px-[0.875em]">{@render pie()}</div>{/if}
  <button
    type="button"
    data-testid="achicar-menu"
    title={corto ? 'Agrandar menú' : 'Achicar menú'}
    aria-label={corto ? 'Agrandar menú' : 'Achicar menú'}
    aria-pressed={corto}
    class="g-nav flex min-h-[2.94em] shrink-0 cursor-pointer items-center {corto ? 'justify-center' : 'px-[0.8em]'} gap-[0.8em] rounded-[0.75em] border-0 bg-transparent text-[0.9375em] font-semibold text-marca-claro hover:bg-marca-oscuro"
    onclick={alternar}
  >
    <svg class="size-[1.25em] shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
      ><path d={corto ? 'M13 17l5-5-5-5M6 17l5-5-5-5' : 'M11 17l-5-5 5-5M18 17l-5-5 5-5'}></path></svg
    >{#if !corto}<span>Achicar menú</span>{/if}
  </button>
  {#if corto}
    <div title={sesion} aria-label={sesion} data-testid="sesion-corta" class="my-[0.375em] flex size-[2.25em] shrink-0 items-center justify-center self-center rounded-full bg-superficie-2 text-[0.9375em] font-bold text-marca">{inicial}</div>
  {:else}
    <div class="shrink-0 px-[1em] py-[0.5em] text-[0.875em] leading-[normal] text-marca-claro">{sesion}</div>
  {/if}
</nav>
