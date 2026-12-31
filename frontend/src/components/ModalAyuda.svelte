<script lang="ts">
  // Ayuda de teclas (H o «Teclas»; RF-27, sección 5; C-Teclas): cinco columnas con el texto corto del catálogo
  // (GET /api/caja/teclado, teclado/ayudaColumnas) y un buscador. Manda el catálogo, no la lámina: las teclas de etapas posteriores se ven en gris con su etapa y no se ejecutan; las
  // fijas, las bloqueadas, las reservadas y las sin uso también se muestran. H, Esc o Alt+V la cierran (los
  // resuelve teclado/caja.ts). Toma el foco al abrir (lo tecleado no llega a otro campo) y lo devuelve al cerrar.
  import { columnasAyuda, compactarTeclas } from '../teclado/ayudaColumnas'
  import type { FilaAyuda, FilaFija } from '../teclado/mapa'
  import Boton from './base/Boton.svelte'
  import Buscador from './base/Buscador.svelte'
  import Tecla from './base/Tecla.svelte'
  import Ventana from './base/Ventana.svelte'
  import { normalizarNombre } from '../lib/rubros'

  let {
    filas,
    fijas,
    eliminadas,
    bloqueadas,
    reservadas,
    onCerrar,
  }: {
    filas: FilaAyuda[]
    fijas: FilaFija[]
    eliminadas: string[]
    bloqueadas: string[]
    reservadas: string[]
    /** Tecla que la cierra (H); la resuelve la caja. */
    teclaCerrar: string
    /** ✕ del marco. Sin él (CajaPC todavía no lo pasa), la ✕ manda un Esc como el teclado. */
    onCerrar?: () => void
  } = $props()

  let busqueda = $state('')
  // «P» sola también reimprime en la caja (teclado/caja.ts), salvo que el mapa la use en Escaneo para otra cosa.
  const pLibre = $derived(!filas.some((f) => f.tecla === 'P' && (f.modo === 'escaneo' || f.modo === 'global')))
  const columnas = $derived.by(() => {
    const q = normalizarNombre(busqueda)
    const todas = columnasAyuda(filas, fijas).map((c) => ({
      ...c,
      filas: c.filas.map((f) => {
        if (pLibre && f.acciones.includes('reimprimir_ultimo')) return { ...f, tecla: `P ${f.tecla}` }
        // ← → también pasan de rubro en los productos rápidos (teclado/caja.ts).
        return f.acciones.includes('panel_pestana_1') ? { ...f, tecla: `← → ${f.tecla}` } : f
      }),
    }))
    if (q === '') return todas
    // Una fila puede mostrar varias teclas: alcanza con que se busque una.
    const esTecla = (tecla: string): boolean => tecla.split(' ').some((k) => normalizarNombre(k) === q)
    return todas.map((c) => ({ ...c, filas: c.filas.filter((f) => normalizarNombre(f.texto).includes(q) || esTecla(f.tecla)) }))
  })
  const sinUso = $derived(
    [
      { testid: 'ayuda-eliminadas', texto: 'Sin uso', teclas: eliminadas },
      { testid: 'ayuda-bloqueadas', texto: 'Bloqueadas', teclas: bloqueadas },
      { testid: 'ayuda-reservadas', texto: 'Reservadas', teclas: reservadas },
    ].filter((g) => g.teclas.length > 0),
  )

  function cerrar(): void {
    if (onCerrar) return onCerrar()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }))
  }

  /** Lo que se escribe en el buscador no es un atajo (la H cerraría la ayuda). */
  function alEscribir(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape' && ev.key !== 'Enter') ev.stopPropagation()
  }
</script>

<Ventana titulo="Teclas" idTitulo="titulo-ayuda" onCerrar={cerrar} testid="modal-ayuda" tamano="max-w-285" claseCuerpo="flex flex-col gap-3.5 overflow-hidden px-4 py-3.5">
  <Buscador etiqueta="Buscar en la ayuda" placeholder="Buscá qué querés hacer: «retiro», «factura»…" bind:value={busqueda} onkeydown={alEscribir} />
  <div class="con-teclas sin-aro flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto outline-none" tabindex="-1" data-foco-inicial data-testid="ayuda-cuerpo">
    <div class="grid grid-cols-5 gap-4">
      {#each columnas as c (c.tema)}
        <div class="min-w-0">
          <h3 class="m-0 mb-1 border-b border-linea pb-1 text-control font-extrabold text-azul">{c.titulo}</h3>
          {#each c.filas as f (f.acciones.join() || `fija-${f.tecla}`)}
            <div
              data-testid={f.fija ? 'ayuda-fija' : 'ayuda-fila'}
              data-accion={f.acciones[0]}
              data-acciones={f.acciones.join(' ')}
              data-tecla={f.tecla}
              aria-disabled={f.disponible ? undefined : 'true'}
              class="flex min-h-6.75 items-center justify-between gap-2 text-control leading-tight {f.disponible ? '' : 'text-tinta-suave'}"
            >
              <span class="min-w-0">{f.texto}</span>
              <Tecla tecla={f.tecla} />
            </div>
          {/each}
        </div>
      {/each}
    </div>
    <p class="m-0 text-detalle text-tinta-suave">
      Las letras solas funcionan en Modo Escaneo; mientras buscás o hay una ventana abierta, escriben. Las apagadas son funciones que hoy no están prendidas.
    </p>
    <p class="m-0 text-detalle text-tinta-suave">
      Seña o envase y la nota del ticket no tienen tecla propia: están en el botón Más. Las teclas se cambian en Configuración, y esta lista se arma sola con lo que esté guardado ahí.
    </p>
    {#if sinUso.length > 0}
      <!-- El lienzo no la dibuja: queda para lectores de pantalla. -->
      <p class="sr-only">
        No hacen nada:
        {#each sinUso as g (g.testid)}
          <span data-testid={g.testid} class="mr-2">{g.texto}: <span aria-hidden="true">{compactarTeclas(g.teclas)}</span><span class="sr-only">{g.teclas.join(', ')}</span></span>
        {/each}
      </p>
    {/if}
  </div>
  {#snippet pie()}
    <!-- En el pie para que la ayuda siga entrando sin desplazar a 1366 × 768 (auditoría U-074). -->
    <p class="m-0 mr-auto min-w-0 self-center text-control font-semibold">Mantené Alt y las teclas se ven sobre cada botón.</p>
    <Boton variante="principal" tamano="codigo" onclick={cerrar}>Cerrar</Boton>
  {/snippet}
</Ventana>
