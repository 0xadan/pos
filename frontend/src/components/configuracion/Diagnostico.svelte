<script lang="ts">
  // Diagnóstico (lámina H-Diagnostico): probar el lector (y fijar su velocidad), ver qué teclas llegan, medir la
  // pantalla con un ticket largo de mentira y «Cómo está todo» (GET /api/diagnostico, ADR 0092, solo Dueño). Ninguna
  // prueba cambia datos.
  import { onMount, tick, untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_UMBRAL_LECTOR, UMBRAL_LECTOR_MAX_MS, UMBRAL_LECTOR_MIN_MS, parsearUmbralLector } from '../../lib/configuracionVista'
  import { usarTecla } from '../../lib/volver'
  import { api } from '../../stores/sesion.svelte'
  import { teclado } from '../../stores/teclado.svelte'
  import { idDeEvento } from '../../teclado/mapa'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Estado from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'
  import { mensajeDe, type GuardarSeccion } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let { flags, guardar }: { flags?: Configuracion['flags']; guardar?: GuardarSeccion } = $props()

  // --- Lector ---
  const guardado = $derived(flags === undefined ? '' : String(flags.valores.lector_umbral_ms))
  const editable = $derived(flags?.catalogo.some((f) => f.clave === 'lector_umbral_ms' && f.editable) === true)
  let umbral = $state(untrack(() => (flags === undefined ? '' : String(flags.valores.lector_umbral_ms))))
  let estado = $state('')
  let error = $state('')
  let errorUmbral = $state('')
  let tiempos: number[] = []
  let medida = $state<{ media: number; max: number } | null>(null)
  const anda = $derived(medida !== null && medida.max < Number(guardado || 50))

  function medir(): void {
    if (tiempos.length < 2) {
      tiempos = []
      return
    }
    const saltos = tiempos.slice(1).map((t, i) => t - tiempos[i])
    medida = { media: Math.round(saltos.reduce((a, b) => a + b, 0) / saltos.length), max: Math.round(Math.max(...saltos)) }
    tiempos = []
  }
  function alEscribirCodigo(ev: KeyboardEvent): void {
    if (ev.key === 'Enter') medir()
    else if (ev.key.length === 1) tiempos.push(ev.timeStamp)
  }
  function campoLector(el: HTMLInputElement): () => void {
    // La ráfaga del lector no llega con su Enter: la vista avisa con este evento (views/Configuracion).
    el.addEventListener('lectura-prueba', medir)
    return () => el.removeEventListener('lectura-prueba', medir)
  }

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    errorUmbral = ''
    const valor = parsearUmbralLector(umbral)
    if (valor === null) {
      errorUmbral = MENSAJE_UMBRAL_LECTOR
      return
    }
    try {
      estado = await guardar!('flags', { lector_umbral_ms: valor })
    } catch (e) {
      error = mensajeDe(e)
    }
  }

  // --- Teclas ---
  const TECLAS = ['Esc', 'F1', 'F2', 'F3', 'F4', 'F5', 'F6', 'Q', 'W', 'E', 'R', 'T', 'Y', 'A', 'S', 'D', 'F', 'G', 'H', 'Z', 'X', 'C', 'B', 'Alt', 'Espacio', 'Enter', '+', '−']
  let probadas = $state<string[]>([])
  let ultima = $state('')
  let queHace = $state('')

  function nombreTecla(ev: KeyboardEvent): string {
    if (ev.key === ' ') return 'Espacio'
    if (ev.key === 'Escape') return 'Esc'
    if (ev.key === '-') return '−'
    return ev.key.length === 1 ? ev.key.toUpperCase() : ev.key
  }

  function alTeclear(ev: KeyboardEvent): void {
    const destino = ev.target as HTMLElement
    if (ev.key === 'Tab' || destino.tagName === 'INPUT' || document.querySelector('[role="dialog"]')) return
    const activa = destino.closest('button, a') !== null && (ev.key === 'Enter' || ev.key === ' ')
    // Que la tecla probada no recargue la página ni saque de la pantalla.
    if (!activa) ev.preventDefault()
    if (ev.key === 'Escape') usarTecla(ev)
    const nombre = nombreTecla(ev)
    if (!probadas.includes(nombre)) probadas.push(nombre)
    ultima = ev.altKey && ev.key !== 'Alt' ? `Alt + ${nombre}` : nombre
    const id = idDeEvento(ev)
    const atajo = id === null ? undefined : teclado.estado.config?.atajos.find((a) => a.tecla === id)
    queHace = atajo?.descripcion ?? 'Nada'
  }

  // --- Ticket largo ---
  const PRODUCTOS = 50
  let renglones = $state(0)
  let lista = $state<HTMLElement>()
  let ticket = $state<{ media: number; max: number } | null>(null)
  let probandoTicket = $state(false)

  async function probarTicket(): Promise<void> {
    if (probandoTicket) return
    probandoTicket = true
    ticket = null
    renglones = 0
    await tick()
    let total = 0
    let max = 0
    for (let i = 0; i < PRODUCTOS; i++) {
      const inicio = performance.now()
      renglones = i + 1
      await tick()
      void lista?.offsetHeight
      const ms = performance.now() - inicio
      total += ms
      max = Math.max(max, ms)
    }
    ticket = { media: Math.max(1, Math.round(total / PRODUCTOS)), max: Math.max(1, Math.round(max)) }
    probandoTicket = false
  }

  // --- Cómo está todo ---
  interface Renglon {
    que: string
    estado: 'OK' | 'FALLA' | 'AVISO'
    detalle: string
  }
  const ROTULOS: Record<string, string> = {
    impresora: 'Impresora',
    cajon: 'Cajón',
    internet: 'Internet',
    mercado_pago: 'Mercado Pago',
    arca: 'ARCA',
    drive: 'Google Drive',
    reloj: 'Reloj de la PC',
    ultima_copia: 'Última copia',
    disco: 'Disco',
    ups: 'Batería (UPS)',
    version: 'Versión del sistema',
    udev: 'Regla de la impresora',
    grupos: 'Grupos del usuario',
    cups: 'CUPS',
    carpetas: 'Carpetas',
  }
  let todo = $state<Renglon[] | null>(null)
  let errorTodo = $state('')
  let revisando = $state(false)
  let impreso = $state<{ tipo: 'listo' | 'error'; texto: string } | null>(null)

  async function revisar(): Promise<void> {
    revisando = true
    errorTodo = ''
    try {
      todo = (await api.pedir<{ renglones: Renglon[] }>('GET', '/api/diagnostico')).renglones
    } catch (e) {
      todo = null
      errorTodo = mensajeDe(e)
    } finally {
      revisando = false
    }
  }
  async function imprimir(): Promise<void> {
    impreso = null
    try {
      await api.pedir<unknown>('POST', '/api/diagnostico/imprimir')
      impreso = { tipo: 'listo', texto: 'Se mandó a la impresora.' }
    } catch (e) {
      impreso = { tipo: 'error', texto: mensajeDe(e) }
    }
  }
  const tonoDe = (r: Renglon) => (r.estado === 'FALLA' ? 'error' : r.estado === 'AVISO' ? 'atencion' : r.que === 'version' ? 'info' : 'listo')

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void revisar()
    void probarTicket()
  })
</script>

<svelte:window onkeydown={alTeclear} />

<SeccionConfig titulo="Diagnóstico" claseCuerpo="grid gap-3 min-[1440px]:grid-rows-[minmax(min-content,1fr)] grid-cols-[minmax(0,1fr)_minmax(0,1fr)_27.4rem] max-[1439px]:grid-cols-2 max-[1439px]:auto-rows-max max-[1099px]:grid-cols-1">
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}

  <div class="col-span-2 grid min-w-0 grid-cols-2 grid-rows-[auto_1fr] gap-3 max-[1099px]:col-span-1 max-[1099px]:grid-cols-1">
    <Panel titulo="Lector de códigos" testid="diagnostico-lector">
      <input
        {@attach campoLector}
        class="h-10 w-full rounded-control border-2 border-azul bg-superficie px-3 text-panel font-semibold"
        aria-label="Escaneá un producto"
        placeholder="Escaneá un producto"
        autocomplete="off"
        data-prueba-lector
        onkeydown={alEscribirCodigo}
        onfocus={(ev) => ev.currentTarget.select()}
      />
      <dl class="m-0 rounded-bloque border border-linea text-control">
        <div class="flex min-h-9 items-center justify-between gap-2 border-b border-linea-renglon px-3">
          <dt>Tiempo entre teclas del lector</dt>
          <dd class="num m-0 font-bold">{medida ? `${medida.media} ms` : '—'}</dd>
        </div>
        <div class="flex min-h-9 items-center justify-between gap-2 px-3">
          <dt>Lo más lento que escribió</dt>
          <dd class="num m-0 font-bold">{medida ? `${medida.max} ms` : '—'}</dd>
        </div>
      </dl>
      {#if editable}
        <div class="flex items-end gap-2" data-testid="flag-lector_umbral_ms">
          <Campo
            class="flex-1"
            rotulo="Más rápido que esto, es el lector"
            unidad="ms"
            id="flag-umbral"
            inputmode="numeric"
            data-clave="lector_umbral_ms"
            value={umbral}
            error={errorUmbral || null}
            oninput={(ev) => {
              umbral = ev.currentTarget.value
              errorUmbral = ''
            }}
          />
          <Boton tamano="codigo" aria-label="Guardar · PIN" title="Va de {UMBRAL_LECTOR_MIN_MS} a {UMBRAL_LECTOR_MAX_MS} ms" disabled={umbral === guardado} onclick={() => void alGuardar()}>Guardar</Boton>
        </div>
      {/if}
      {#if medida}
        <Aviso tipo={anda ? 'listo' : 'atencion'} titulo={anda ? 'El lector anda bien.' : 'Llega lento.'} texto={anda ? 'Escribe mucho más rápido que una persona.' : 'Si el lector corta los códigos, subí el número de arriba.'} />
      {/if}
      <p class="m-0 text-detalle text-tinta-suave">Escaneá cualquier producto con el cursor en el recuadro.</p>
    </Panel>

    <Panel titulo="Prueba de teclas" testid="diagnostico-teclas">
      <ul class="m-0 flex list-none flex-wrap gap-1 p-0" aria-label="Teclas probadas">
        {#each TECLAS as t (t)}
          {@const ok = probadas.includes(t)}
          <li class="flex h-7.5 min-w-7.5 items-center justify-center rounded-control border px-2 text-control font-bold {ok ? 'border-azul bg-azul-claro' : 'border-borde-control'}">
            {t}{#if ok}<span class="sr-only"> (probada)</span>{/if}
          </li>
        {/each}
      </ul>
      <dl class="m-0 rounded-bloque border border-linea text-control" data-testid="diagnostico-ultima">
        <div class="flex min-h-9 items-center justify-between gap-2 border-b border-linea-renglon px-3">
          <dt>Última tecla</dt>
          <dd class="m-0 font-bold">{ultima || '—'}</dd>
        </div>
        <div class="flex min-h-9 items-center justify-between gap-2 px-3">
          <dt>Qué hace en la caja</dt>
          <dd class="m-0 text-right font-bold">{queHace || '—'}</dd>
        </div>
      </dl>
      <p class="m-0 text-detalle text-tinta-suave">Apretá cualquier tecla para ver si llega. Las marcadas ya se probaron.</p>
      <Boton class="self-start" variante="fantasma" tamano="chico" href="#/prueba-teclas" data-testid="diagnostico-abrir-prueba-teclas">Prueba completa de teclas</Boton>
    </Panel>

    <Panel titulo="Prueba con un ticket largo" class="col-span-2 max-[1099px]:col-span-1" testid="diagnostico-ticket">
      <dl class="m-0 rounded-bloque border border-linea text-control">
        <div class="flex min-h-9 items-center justify-between gap-2 border-b border-linea-renglon px-3">
          <dt>Ticket de prueba</dt>
          <dd class="num m-0 font-bold">{PRODUCTOS} productos</dd>
        </div>
        <div class="flex min-h-9 items-center justify-between gap-2 border-b border-linea-renglon px-3">
          <dt>Agregar cada producto</dt>
          <dd class="num m-0 font-bold">{ticket ? `${ticket.media} ms` : '—'}</dd>
        </div>
        <div class="flex min-h-9 items-center justify-between gap-2 px-3">
          <dt>Lo más lento</dt>
          <dd class="num m-0 font-bold">{ticket ? `${ticket.max} ms` : '—'}</dd>
        </div>
      </dl>
      {#if ticket}
        <Aviso tipo={ticket.max < 100 ? 'listo' : 'atencion'} titulo={ticket.max < 100 ? 'La caja responde rápido con un ticket largo.' : 'La pantalla tarda con un ticket largo.'} />
      {/if}
      <div class="flex items-center gap-2">
        <Boton disabled={probandoTicket} onclick={() => void probarTicket()}>Probar de nuevo</Boton>
        <Boton variante="fantasma" tamano="chico" href="#/prueba-ram" data-testid="diagnostico-abrir-prueba-ram">Prueba de memoria</Boton>
      </div>
      <p class="m-0 text-detalle text-tinta-suave">Arma un ticket de {PRODUCTOS} productos de mentira para ver si la pantalla se pone lenta. No toca las ventas.</p>
      <div class="invisible h-0 overflow-hidden" aria-hidden="true" bind:this={lista}>
        {#each { length: renglones }, i (i)}<div class="flex justify-between"><span>Producto {i + 1}</span><span>$1.000</span></div>{/each}
      </div>
    </Panel>
  </div>

  <Panel titulo="Cómo está todo" class="max-[1439px]:col-span-2 max-[1099px]:col-span-1" testid="diagnostico-estado">
    {#if errorTodo}<Aviso tipo="error" titulo={errorTodo} rol="alert" />{/if}
    {#if todo}
      <div class="overflow-hidden rounded-bloque border border-linea">
        <table class="w-full border-collapse text-control" aria-label="Cómo está todo">
          <thead class="bg-azul text-left text-detalle text-white">
            <tr><th class="h-8 w-40 px-3 font-bold">Qué</th><th class="px-3 font-bold">Cómo está</th></tr>
          </thead>
          <tbody>
            {#each todo as r (r.que)}
              <tr class="border-b border-linea-renglon last:border-b-0" data-testid="diagnostico-{r.que}">
                <th class="h-9 px-3 text-left font-normal whitespace-nowrap">{ROTULOS[r.que] ?? r.que}</th>
                <td class="px-3 py-1"><Estado tono={tonoDe(r)} texto={r.detalle} class="wrap-anywhere whitespace-normal! [&>span]:whitespace-normal!" /></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else if !errorTodo}
      <p class="m-0 text-control text-tinta-suave">Revisando…</p>
    {/if}
    <div class="flex flex-wrap items-center gap-2">
      <Boton disabled={revisando} onclick={() => void revisar()}>Revisar todo de nuevo</Boton>
      <Boton icono="impresora" disabled={todo === null} onclick={() => void imprimir()}>Imprimir el diagnóstico</Boton>
    </div>
    {#if impreso}<Aviso tipo={impreso.tipo} titulo={impreso.texto} onCerrar={() => (impreso = null)} />{/if}
    <p class="m-0 text-detalle text-tinta-suave">Si llamás a quien te instaló el sistema, leele esta tabla. El sistema se actualiza por terminal y siempre se puede volver a la versión anterior.</p>
  </Panel>
</SeccionConfig>
