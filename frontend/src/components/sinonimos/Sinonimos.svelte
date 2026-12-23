<script lang="ts">
  // Sinónimos de búsqueda (RF-87, T-PC5-11; dibujos de estilo Almacén `Sinonimos*`): subpágina de Productos con la
  // lista (palabra, sentido, equivale a, estado, Activar/Desactivar) y el alta en un pie fijo. Solo Dueño, sin PIN.
  // La lógica (validar, armar el cuerpo, a qué campo va cada error) vive en `lib/sinonimosVista.ts`.
  import { untrack } from 'svelte'
  import { clasesRubro } from '../../lib/rubros'
  import type { Categoria, Rubro } from '../../lib/productosApi'
  import type { ClienteSinonimos, Sinonimo, TipoSinonimo } from '../../lib/sinonimosApi'
  import { BORRADOR_VACIO, enviarAlta, errorDelServidor, sentido, type CampoSinonimo, type ErrorCampo } from '../../lib/sinonimosVista'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import Insignia from '../gestion/Insignia.svelte'

  interface Props {
    sinonimosApi: ClienteSinonimos
    categorias: Categoria[]
    rubros: Rubro[]
    /** `busqueda.tolerante` de las opciones; null = todavía no se sabe. */
    tolerante: boolean | null
    alVolver: () => void
    /** Lista ya cargada (pruebas de HTML inicial): evita la primera carga. */
    inicial?: Sinonimo[]
  }
  let { sinonimosApi, categorias, rubros, tolerante, alVolver, inicial }: Props = $props()

  const COLS_LISTA = 'grid-cols-[13.75em_2.5em_minmax(0,1fr)_6em]'
  const CLASE_FILA = 'grid min-h-[3.5625em] items-center gap-[1em] border-b border-superficie-2 px-[1.125em]'
  const CLASE_TITULO_COL = 'text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase'
  const TIPOS: readonly { id: TipoSinonimo; texto: string }[] = [
    { id: 'PALABRA', texto: 'Otra palabra' },
    { id: 'CATEGORIA', texto: 'Una categoría' },
  ]

  let lista = $state<Sinonimo[] | null>(untrack(() => inicial ?? null))
  let errorCarga = $state(false)
  let errorFila = $state<string | null>(null)
  let trabajando = $state(false)

  let tipo = $state<TipoSinonimo>('PALABRA')
  let termino = $state('')
  let equivalente = $state('')
  let categoriaTxt = $state('')
  let ambos = $state(BORRADOR_VACIO.ambosSentidos)
  let error = $state<ErrorCampo | null>(null)

  const categoriasActivas = $derived(categorias.filter((c) => c.activo))
  const rubroDe = $derived(new Map(rubros.map((r) => [r.id, r.nombre])))
  const simboloAlta = $derived(tipo === 'PALABRA' && ambos ? sentido(true) : sentido(false))

  function puntoDe(s: Sinonimo): string {
    const cat = categorias.find((c) => c.id === s.categoriaId)
    return clasesRubro(cat ? (rubroDe.get(cat.rubroId) ?? '') : '').punto
  }

  async function cargar(): Promise<void> {
    errorCarga = false
    try {
      lista = await sinonimosApi.listar()
    } catch {
      errorCarga = true
    }
  }

  $effect(() => {
    if (untrack(() => lista) === null) void cargar()
  })

  async function cambiarEstado(s: Sinonimo): Promise<void> {
    if (trabajando) return
    trabajando = true
    errorFila = null
    try {
      const nuevo = await (s.activo ? sinonimosApi.desactivar(s.id) : sinonimosApi.activar(s.id))
      lista = (lista ?? []).map((x) => (x.id === nuevo.id ? nuevo : x))
    } catch (e) {
      errorFila = errorDelServidor(e).mensaje
    } finally {
      trabajando = false
    }
  }

  function elegirTipo(t: TipoSinonimo): void {
    tipo = t
    error = null
  }

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (trabajando) return
    trabajando = true
    error = null
    try {
      const r = await enviarAlta(sinonimosApi, { tipo, termino, equivalente, categoriaId: categoriaTxt, ambosSentidos: ambos })
      if (!r.ok) {
        error = r.error
        return
      }
      termino = ''
      equivalente = ''
      categoriaTxt = ''
      ambos = true
      await cargar()
    } finally {
      trabajando = false
    }
  }

  const rojo = (campo: CampoSinonimo): boolean => error?.campo === campo
</script>

<CabeceraGestion titulo="Sinónimos de búsqueda" miga={[{ texto: 'Productos', href: '#/productos' }, { texto: 'Sinónimos de búsqueda' }]}>
  {#snippet acciones()}
    <button type="button" class="boton-gestion" onclick={alVolver}>Volver a la lista</button>
  {/snippet}
</CabeceraGestion>
<p class="m-0 text-[0.9375em] leading-[1.4] text-tinta-2">Si buscás una palabra, también aparece lo otro. <b class="text-tinta">→</b> solo en un sentido · <b class="text-tinta">↔</b> en los dos.</p>

{#if tolerante === false}
  <AvisoGestion tono="aviso" texto="Los sinónimos no se usan: la búsqueda tolerante está apagada." testid="sinonimos-apagada" />
{/if}
{#if errorFila}
  <AvisoGestion tono="error" texto={errorFila} onCerrar={() => (errorFila = null)} testid="sinonimos-error-fila" />
{/if}

{#if errorCarga}
  <AvisoGestion tono="error" texto="No se pudieron cargar los sinónimos." testid="sinonimos-error-carga">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current! bg-superficie font-bold text-error-texto!" onclick={() => void cargar()}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{:else}
  <section class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-[0.75em] border border-borde bg-superficie leading-[normal]" aria-label="Sinónimos">
    <div role="table" aria-label="Lista de sinónimos" class="flex min-h-0 flex-1 flex-col">
      <div role="row" class="grid h-[2.5625em] shrink-0 items-center gap-[1em] border-b border-borde bg-suave px-[1.125em] {COLS_LISTA}">
        <span role="columnheader" class={CLASE_TITULO_COL}>Palabra</span>
        <span role="columnheader"><span class="sr-only">Sentido</span></span>
        <span role="columnheader" class={CLASE_TITULO_COL}>Equivale a</span>
        <span role="columnheader" class={CLASE_TITULO_COL}>Usarlo</span>
      </div>
      <div class="flex min-h-0 flex-1 flex-col overflow-y-auto">
        {#if lista !== null && lista.length === 0}
          <EstadoVacio icono="lupa" texto="Todavía no hay sinónimos." testid="sinonimos-vacia" />
        {:else}
          {#each lista ?? [] as s (s.id)}
            {@const sen = sentido(s.tipo === 'PALABRA' && s.ambosSentidos)}
            <div role="row" class="{CLASE_FILA} {COLS_LISTA} {s.activo ? '' : 'text-tinta-2'}" data-testid="sinonimo-{s.termino}" data-activo={s.activo}>
              <span role="cell" class="truncate text-[1em] font-semibold">{s.termino}</span>
              <span role="cell" class="text-center text-[1.375em] leading-none font-bold"><span aria-hidden="true">{sen.simbolo}</span><span class="sr-only">{sen.nombre}</span></span>
              <span role="cell" class="flex min-w-0 items-center gap-[0.5em] text-[1em]">
                {#if s.tipo === 'CATEGORIA'}
                  <span class="size-[0.65em] shrink-0 rounded-[0.1875em] {puntoDe(s)}" aria-hidden="true"></span>
                  <span class="truncate">{s.categoriaNombre ?? ''}</span>
                  <Insignia tono="neutra" texto="Categoría" />
                {:else}
                  <span class="truncate">{s.equivalente ?? ''}</span>
                {/if}
              </span>
              <span role="cell" class="flex items-center">
                <label class="inline-flex min-h-[2.75em] cursor-pointer items-center">
                  <input
                    type="checkbox"
                    role="switch"
                    class="peer sr-only"
                    checked={s.activo}
                    disabled={trabajando}
                    aria-label="Usar este sinónimo: {s.termino}"
                    data-testid="sinonimo-alternar-{s.termino}"
                    onchange={() => void cambiarEstado(s)}
                  />
                  <span aria-hidden="true" class="flex h-[1.75em] w-[3em] items-center rounded-full p-[0.1875em] transition-colors peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-foco {s.activo ? 'justify-end bg-marca' : 'justify-start bg-borde-fuerte'}"><span class="size-[1.375em] rounded-full bg-white shadow-[0_1px_2px_rgb(0_0_0/0.2)]"></span></span>
                  <span class="sr-only" data-testid="sinonimo-estado-{s.termino}">{s.activo ? 'Activo' : 'Inactivo'}</span>
                </label>
              </span>
            </div>
          {/each}
        {/if}
      </div>
    </div>

    <form class="flex shrink-0 flex-col gap-[0.75em] border-t border-superficie-2 bg-suave px-[1.125em] py-[1em]" onsubmit={(ev) => void agregar(ev)} data-testid="sinonimos-alta" novalidate>
      <div class="flex items-center gap-[1em]">
        <span class="etiqueta-campo">Nuevo sinónimo</span>
        <div class="inline-flex gap-[0.25em] rounded-[0.75em] bg-superficie-2 p-[0.25em]" role="radiogroup" aria-label="Qué se agrega" data-testid="sinonimo-tipo">
          {#each TIPOS as t (t.id)}
            <button
              type="button"
              role="radio"
              aria-checked={tipo === t.id}
              data-testid="sinonimo-tipo-{t.id}"
              class="h-[2.8235em] min-w-[8.8235em] rounded-[0.5294em] px-[1.1765em] text-[1.0625em] leading-[normal] whitespace-nowrap {tipo === t.id ? 'bg-superficie font-bold text-tinta shadow-sm' : 'font-semibold text-tinta-suave'}"
              onclick={() => elegirTipo(t.id)}>{t.texto}</button
            >
          {/each}
        </div>
      </div>
      <div class="grid grid-cols-[13.75em_2.5em_minmax(0,1fr)_auto_auto] items-end gap-[1em]">
        <CampoGestion etiqueta="Palabra" para="sinonimo-termino">
          <input id="sinonimo-termino" bind:value={termino} class="campo-gestion" type="text" autocomplete="off" maxlength="80" aria-invalid={rojo('termino') ? 'true' : undefined} aria-describedby={error ? 'sinonimo-error' : undefined} data-testid="sinonimo-termino" />
        </CampoGestion>
        <span class="flex h-[3.25em] items-center justify-center leading-none" role="img" aria-label={simboloAlta.nombre}><span class="text-[1.375em] font-bold" aria-hidden="true">{simboloAlta.simbolo}</span></span>
        {#if tipo === 'PALABRA'}
          <CampoGestion etiqueta="Equivale a" para="sinonimo-equivalente">
            <input id="sinonimo-equivalente" bind:value={equivalente} class="campo-gestion" type="text" autocomplete="off" maxlength="80" aria-invalid={rojo('equivalente') ? 'true' : undefined} aria-describedby={error ? 'sinonimo-error' : undefined} data-testid="sinonimo-equivalente" />
          </CampoGestion>
        {:else}
          <CampoGestion etiqueta="Categoría" para="sinonimo-categoria">
            <div class={rojo('categoria') ? '[&_select]:border-error [&_select]:border-2' : ''} data-invalido={rojo('categoria') ? 'true' : undefined}>
              <Desplegable id="sinonimo-categoria" bind:valor={categoriaTxt} testid="sinonimo-categoria">
                <option value="">Elegí la categoría</option>
                {#each categoriasActivas as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
              </Desplegable>
            </div>
          </CampoGestion>
        {/if}
        {#if tipo === 'PALABRA'}
          <label class="flex h-[3.25em] cursor-pointer items-center gap-[0.75em] text-[1em] leading-[normal]">
            <input type="checkbox" bind:checked={ambos} class="size-[1.5em] accent-tinta" data-testid="sinonimo-ambos" />
            En los dos sentidos
          </label>
        {:else}
          <span></span>
        {/if}
        <button type="submit" class="boton-gestion h-[3.4667em]" disabled={trabajando} data-testid="sinonimo-agregar">Agregar sinónimo</button>
      </div>
      {#if error}
        <p id="sinonimo-error" class="m-0 text-[0.875em] font-semibold text-error" role="alert" data-testid="sinonimo-error" data-campo={error.campo ?? ''}>✕ {error.mensaje}</p>
      {/if}
    </form>
  </section>
{/if}
