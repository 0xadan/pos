<script lang="ts">
  // Sinónimos de búsqueda (P-Sinonimos; RF-87): el alta arriba y la lista (si escriben, busca también, vale, prendido).
  // Solo Dueño, sin PIN. Se apagan o se quitan («Quitar»). La lógica (validar, armar el cuerpo, a qué campo va cada error) vive en
  // `lib/sinonimosVista.ts`.
  import { untrack } from 'svelte'
  import type { Categoria, Rubro } from '../../lib/productosApi'
  import type { ClienteSinonimos, Sinonimo, TipoSinonimo } from '../../lib/sinonimosApi'
  import { BORRADOR_VACIO, enviarAlta, errorDelServidor, type CampoSinonimo, type ErrorCampo } from '../../lib/sinonimosVista'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Llave from '../base/Llave.svelte'
  import Panel from '../base/Panel.svelte'

  interface Props {
    sinonimosApi: ClienteSinonimos
    categorias: Categoria[]
    rubros: Rubro[]
    /** `busqueda.tolerante` de las opciones; null = todavía no se sabe. */
    tolerante: boolean | null
    /** Lista ya cargada (pruebas de HTML inicial): evita la primera carga. */
    inicial?: Sinonimo[]
  }
  let { sinonimosApi, categorias, tolerante, inicial }: Props = $props()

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

  async function quitar(s: Sinonimo): Promise<void> {
    if (trabajando) return
    trabajando = true
    errorFila = null
    try {
      await sinonimosApi.quitar(s.id)
      lista = (lista ?? []).filter((x) => x.id !== s.id)
    } catch (e) {
      errorFila = errorDelServidor(e).mensaje
    } finally {
      trabajando = false
    }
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

<Panel titulo="Sinónimos de búsqueda{lista === null ? '' : ` · ${lista.length}`}" class="min-h-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
  <Aviso tipo="info" titulo="La búsqueda ya perdona errores de tipeo." texto="Los sinónimos son para palabras distintas que quieren decir lo mismo." class="shrink-0" />
  {#if tolerante === false}
    <Aviso tipo="atencion" texto="Los sinónimos no se usan: la búsqueda tolerante está apagada." testid="sinonimos-apagada" accion={{ texto: 'Ir a Configuración', href: '#/configuracion' }} />
  {/if}
  {#if errorFila}<Aviso tipo="error" texto={errorFila} rol="alert" onCerrar={() => (errorFila = null)} testid="sinonimos-error-fila" />{/if}

  {#if errorCarga}
    <Aviso tipo="error" texto="No se pudieron cargar los sinónimos." rol="alert" testid="sinonimos-error-carga" accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
  {:else}
    <form class="flex shrink-0 flex-wrap items-end gap-2" onsubmit={(ev) => void agregar(ev)} data-testid="sinonimos-alta" novalidate>
      <Campo rotulo="Si escriben" bind:value={termino} maxlength={80} invalido={rojo('termino')} aria-describedby={error ? 'sinonimo-error' : undefined} data-testid="sinonimo-termino" class="min-w-40 flex-[2]" />
      <ListaElegir rotulo="Busca también" bind:value={tipo} onchange={() => (error = null)} data-testid="sinonimo-tipo" class="w-44">
        <option value="PALABRA">Una palabra</option>
        <option value="CATEGORIA">Una categoría</option>
      </ListaElegir>
      {#if tipo === 'PALABRA'}
        <Campo rotulo="Palabra o categoría" bind:value={equivalente} maxlength={80} invalido={rojo('equivalente')} aria-describedby={error ? 'sinonimo-error' : undefined} data-testid="sinonimo-equivalente" class="min-w-44 flex-[3]" />
        <Casilla bind:checked={ambos} data-testid="sinonimo-ambos" class="h-8.5">En los dos sentidos</Casilla>
      {:else}
        <ListaElegir rotulo="Palabra o categoría" bind:value={categoriaTxt} error={rojo('categoria') ? 'Elegí la categoría.' : null} data-testid="sinonimo-categoria" class="min-w-44 flex-[3]">
          <option value="">Elegí la categoría</option>
          {#each categoriasActivas as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
        </ListaElegir>
      {/if}
      <Boton variante="principal" tamano="encabezado" icono="mas" type="submit" disabled={trabajando} data-testid="sinonimo-agregar">Agregar</Boton>
    </form>
    {#if error}
      <p id="sinonimo-error" class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert" data-testid="sinonimo-error" data-campo={error.campo ?? ''}><Icono nombre="atencion" tamano={13} />{error.mensaje}</p>
    {/if}

    {#if lista !== null && lista.length === 0}
      <EstadoVacio titulo="Todavía no hay sinónimos." testid="sinonimos-vacia" />
    {:else}
      <div class="shrink-0 overflow-hidden rounded-control border border-linea">
        <table class="w-full table-fixed border-collapse text-control" aria-label="Lista de sinónimos">
          <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
            <tr class="h-6.5">
              <th class="w-[17%] pl-3 text-left">Si escriben</th>
              <th class="text-left">Busca también</th>
              <th class="w-[22%] text-left">Vale</th>
              <th class="w-36"><span class="sr-only">Prendido</span></th>
              <th class="w-25"><span class="sr-only">Quitar</span></th>
            </tr>
          </thead>
          <tbody>
            {#each lista ?? [] as s (s.id)}
              <tr class="h-10 border-b border-linea-renglon last:border-b-0" data-testid="sinonimo-{s.termino}" data-activo={s.activo}>
                <td class="truncate pl-3 font-bold">{s.termino}</td>
                <td class="truncate">{s.tipo === 'CATEGORIA' ? `categoría ${s.categoriaNombre ?? ''}` : (s.equivalente ?? '')}</td>
                <td class="truncate">{s.tipo === 'PALABRA' && s.ambosSentidos ? 'En los dos sentidos' : 'Solo en este sentido'}</td>
                <td>
                  <span data-testid="sinonimo-estado-{s.termino}">
                    <Llave
                      prendida={s.activo}
                      onCambiar={() => void cambiarEstado(s)}
                      texto="Usar este sinónimo: {s.termino}"
                      textoOculto
                      deshabilitado={trabajando}
                      palabras={['Prendido', 'Apagado']}
                      testid="sinonimo-alternar-{s.termino}"
                      tamano="chica"
                      tono="listo"
                    />
                  </span>
                </td>
                <td><Boton tamano="renglon" data-testid="sinonimo-quitar-{s.termino}" aria-label="Quitar {s.termino}" disabled={trabajando} onclick={() => void quitar(s)}>Quitar</Boton></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  {/if}
</Panel>
