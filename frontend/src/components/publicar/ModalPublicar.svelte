<script lang="ts">
  // «Publicar en WhatsApp» (RF-57, RF-73, RF-85; lámina P-WhatsApp; T-CERO-05). Izquierda: las ofertas de la pieza (vigentes,
  // hasta 6) y las fotos de otros productos; centro: la vista previa (canvas); derecha: formato, texto y la propuesta con IA.
  // En el pie, las tres acciones. La pieza es la de la lámina, de renglones (lib/publicar/piezaVarias), con una oferta o con
  // varias. Qué pasa al copiar y marcar publicada vive en lib/publicar/control.ts.
  // El sistema no manda nada: «Abrir WhatsApp Web» es un enlace externo.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { crearClienteAsistente } from '../../lib/asistenteApi'
  import { crearClienteConfiguracion } from '../../lib/configuracionApi'
  import { crearClienteDifundir, type FotoCatalogo, type PiezaVarias } from '../../lib/difundirApi'
  import { seAbrioEnlace } from '../../lib/enlaceExterno'
  import type { Oferta } from '../../lib/ofertasApi'
  import { sinProductos } from '../../lib/ofertasVista'
  import { crearClienteProductos, type Producto } from '../../lib/productosApi'
  import { crearClientePublicacion, type ClientePublicacion, type Publicacion } from '../../lib/publicacionApi'
  import { avisoDe, crearControlPublicar, publicadaVisible, type EstadoPublicar } from '../../lib/publicar/control'
  import { aPng, pintarArmada } from '../../lib/publicar/lienzo'
  import { armarPiezaVarias, conFotosExtra, type Formato } from '../../lib/publicar/piezaVarias'
  import { copiarImagen, copiarTexto, hayInternet, suscribirRed } from '../../lib/publicar/portapapeles'
  import { textoPublicada } from '../../lib/publicar/textos'
  import { clienteOfertas } from '../../stores/ofertasAlertas.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Estado from '../base/Estado.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Ventana from '../base/Ventana.svelte'
  import ModalPIN from '../configuracion/ModalPIN.svelte'
  import BuscarProductoOferta from '../ofertas/BuscarProductoOferta.svelte'
  import Cargando from '../base/Cargando.svelte'

  interface Props {
    ofertaId: number
    onCerrar: () => void
    /** Para pruebas: cliente de la publicación. */
    cliente?: ClientePublicacion
    /** Para pruebas: nombre del comercio. */
    obtenerComercio?: () => Promise<string>
  }
  let { ofertaId, onCerrar, cliente = crearClientePublicacion(api), obtenerComercio = nombreDelComercio }: Props = $props()

  const MAXIMO = 6
  const difundir = crearClienteDifundir(api)
  const productosApi = crearClienteProductos(api)

  async function nombreDelComercio(): Promise<string> {
    const c = await crearClienteConfiguracion(api).obtener()
    const n = c.comercio.valores.nombre_fantasia
    return typeof n === 'string' ? n : ''
  }

  // La ventana se crea con su oferta: se toma el valor inicial a propósito.
  // svelte-ignore state_referenced_locally
  const inicial = ofertaId

  let canvas: HTMLCanvasElement | undefined = $state()
  let estado = $state.raw<EstadoPublicar>({
    carga: 'cargando',
    publicacion: null,
    comercio: '',
    publicadaEn: null,
    imagenCopiada: false,
    textoCopiado: false,
    enLinea: hayInternet(),
    finalizada: false,
    falloCopia: null,
  })
  let formato = $state<Formato>('posteo')
  let texto = $state('')

  let ofertas = $state.raw<Oferta[]>([])
  let elegidas = $state.raw<number[]>([inicial])
  let errorLista = $state(false)
  let extras = $state.raw<number[]>([])
  let fotos = $state.raw<FotoCatalogo[]>([])
  let varias = $state.raw<PiezaVarias | null>(null)
  let buscando = $state(false)
  let errorPieza = $state<string | null>(null)

  let cupo = $state.raw<{ usados: number; total: number } | null>(null)
  let pensando = $state(false)
  let errorIA = $state<string | null>(null)
  let pidiendoPin = $state(false)

  const visibles = $derived(ofertas.filter((o) => (o.vigente && !sinProductos(o)) || o.id === inicial))

  async function cargarPublicacion(ids: readonly number[], productos: readonly number[]): Promise<Publicacion> {
    if (ids.length === 1) {
      const p = await cliente.obtener(ids[0])
      const extra = productos.length > 0 ? await difundir.sumarFotoDelCatalogo(ids[0], [...productos]) : []
      varias = null
      fotos = extra
      return p
    }
    const pieza = await difundir.piezaConVarias([...ids], [...productos])
    if (pieza.ofertas.length === 0) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
    varias = pieza
    fotos = pieza.fotos
    return { ...pieza.ofertas[0], titulo: pieza.titulo, textoPropuesto: pieza.texto, estado: 'ACTIVA', vigente: true, publicadaEn: null }
  }

  let control: ReturnType<typeof crearControlPublicar> | null = null

  /** Cada cambio de ofertas o de fotos arma una pieza nueva: el control anterior se cierra. */
  function armar(): void {
    control?.cerrar()
    errorPieza = null
    const ids = [...elegidas]
    const productos = [...extras]
    const nuevo = crearControlPublicar({
      cliente: {
        obtener: async () => {
          try {
            return await cargarPublicacion(ids, productos)
          } catch (e) {
            errorPieza = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
            throw e
          }
        },
        marcarPublicada: async () => {
          const r = await Promise.all(ids.map((id) => cliente.marcarPublicada(id)))
          return r[0]
        },
      },
      ofertaId: ids[0],
      obtenerComercio,
      enLinea: () => hayInternet(),
      alCambiar: (e) => {
        const primera = estado.publicacion === null && e.publicacion !== null
        estado = e
        if (primera && e.publicacion) {
          texto = e.publicacion.textoPropuesto
        }
      },
      copiarImagen: async () => {
        if (!canvas) return false
        await dibujoTerminado()
        const blob = await aPng(canvas)
        return blob !== null && (await copiarImagen(blob))
      },
      copiarTexto,
    })
    control = nuevo
    void nuevo.cargar()
  }

  const publicacion = $derived(estado.publicacion)
  const aviso = $derived(avisoDe(estado))
  const publicada = $derived(publicadaVisible(estado))
  const lista = $derived(estado.carga === 'lista')
  const sinInternet = $derived(!estado.enLinea)
  const avisoDeRed = $derived(estado.carga === 'lista' && !estado.falloCopia && sinInternet && (aviso?.texto.includes('internet') ?? false))
  const formatos: readonly { id: Formato; nombre: string }[] = [
    { id: 'posteo', nombre: 'Posteo (cuadrado)' },
    { id: 'estado', nombre: 'Estado (vertical)' },
  ]

  // Pinta la pieza al cargar y cuando cambia algo de ella; descarta un dibujo viejo si llega tarde.
  let vuelta = 0
  let dibujo: Promise<unknown> = Promise.resolve()
  /** Se marca publicada solo si WhatsApp Web se abrió. */
  async function alAbrirWhatsApp(): Promise<void> {
    if (await seAbrioEnlace()) await control?.abrirWhatsApp()
  }

  /** Espera a que termine el dibujo vigente: copiar antes sacaría una imagen a medio pintar. */
  async function dibujoTerminado(): Promise<void> {
    let v: number
    do {
      v = vuelta
      await dibujo
    } while (v !== vuelta)
  }
  $effect(() => {
    const p = publicacion
    const c = canvas
    const f = formato
    const com = estado.comercio
    const v = varias
    const urls = fotos.flatMap((x) => (x.fotoUrl === null ? [] : [x.fotoUrl]))
    if (!p || !c) return
    const mia = ++vuelta
    const sigue = () => mia === vuelta
    const ofertasDeLaPieza = v ? v.ofertas : [p]
    untrack(() => {
      const d = pintarArmada(
        c,
        (omitidas, medir) => conFotosExtra(armarPiezaVarias(ofertasDeLaPieza, com, f, medir), urls.filter((u) => !omitidas.has(u))),
        sigue,
      )
      dibujo = d.catch(() => {})
    })
  })

  function elegirFormato(f: Formato): void {
    if (f === formato) return
    formato = f
    control?.imagenCambio()
  }
  function alternarOferta(id: number, marcada: boolean): void {
    const orden = ofertas.map((o) => o.id)
    const nuevas = marcada ? [...elegidas, id] : elegidas.filter((x) => x !== id)
    if (nuevas.length === 0 || nuevas.length > MAXIMO) return
    elegidas = nuevas.sort((a, b) => orden.indexOf(a) - orden.indexOf(b))
    errorIA = null
    armar()
  }

  function sumarFoto(p: Producto): void {
    buscando = false
    if (extras.includes(p.id) || extras.length >= MAXIMO) return
    extras = [...extras, p.id]
    armar()
  }
  function sacarFoto(id: number): void {
    extras = extras.filter((x) => x !== id)
    fotos = fotos.filter((x) => x.productoId !== id)
    armar()
  }

  async function cargarOfertas(): Promise<void> {
    errorLista = false
    try {
      ofertas = await clienteOfertas.listar()
    } catch {
      errorLista = true
    }
  }

  /** Cuánto se usó hoy de la IA; si no se puede saber, no se muestra. */
  async function cargarCupo(): Promise<void> {
    try {
      const e = await crearClienteAsistente(api).estado()
      cupo = { usados: e.usadosHoy, total: e.cupoDiario }
    } catch {
      cupo = null
    }
  }

  async function pedirTexto(): Promise<void> {
    const ids = [...elegidas]
    pensando = true
    errorIA = null
    try {
      const r = await difundir.proponerConIA(ids)
      cupo = r.cupo
      if (ids.join() === elegidas.join()) {
        texto = r.texto
        control?.textoCambio()
      }
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'dueno_sin_verificar') throw e
      errorIA = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      pensando = false
    }
  }

  /** Con el Dueño verificado se pide directo; si no, antes su PIN (ModalPIN). */
  function proponer(): void {
    if (pensando) return
    if (!operador.duenoVerificado) pidiendoPin = true
    else
      void pedirTexto().catch(async (e: unknown) => {
        errorIA = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
        await operador.alPinRequerido()
      })
  }

  onMount(() => {
    const baja = suscribirRed((v) => control?.cambioRed(v))
    armar()
    void cargarOfertas()
    void cargarCupo()
    return () => {
      baja()
      control?.cerrar()
    }
  })

  const ROTULO = 'text-detalle font-bold text-tinta-suave'
</script>

<Ventana titulo="Publicar en WhatsApp" tamano="max-w-245" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto px-4 py-3.5" alinearPie="libre" testid="modal-publicar" testidCerrar="modal-publicar-cerrar" {onCerrar}>
  {#if aviso && !avisoDeRed}
    <Aviso
      tipo={aviso.tono === 'error' ? 'error' : 'atencion'}
      titulo={estado.carga === 'error' && errorPieza ? errorPieza : aviso.texto}
      rol={aviso.tono === 'error' ? 'alert' : 'status'}
      testid="publicar-aviso"
      accion={aviso.reintentar ? { texto: 'Reintentar', onclick: () => void control?.cargar(), testid: 'publicar-reintentar' } : undefined}
    />
  {/if}

  <div class="flex min-w-0 flex-wrap items-start gap-4">
    <div class="flex w-57.5 shrink-0 flex-col gap-1">
      <span class={ROTULO}>Ofertas de la pieza · {elegidas.length} de {MAXIMO}</span>
      {#if errorLista}
        <Aviso tipo="error" titulo="No se pudieron cargar las ofertas." rol="alert" testid="whatsapp-ofertas-error" accion={{ texto: 'Reintentar', onclick: () => void cargarOfertas() }} />
      {/if}
      <ul class="m-0 flex max-h-60 list-none flex-col overflow-y-auto p-0" data-testid="whatsapp-lista">
        {#each visibles as o (o.id)}
          {@const marcada = elegidas.includes(o.id)}
          <li class="flex min-h-8.5 shrink-0 items-center border-b border-linea-renglon">
            <Casilla
              checked={marcada}
              disabled={(marcada && elegidas.length === 1) || (!marcada && elegidas.length >= MAXIMO)}
              onchange={(v) => alternarOferta(o.id, v)}
              data-testid="whatsapp-oferta"
              data-id={o.id}
              class="w-full"
            >
              <span class="block truncate" title={o.titulo}>{o.titulo}</span>
            </Casilla>
          </li>
        {/each}
      </ul>
      <span class="text-detalle text-tinta-suave">Solo las vigentes. Hasta {MAXIMO} por pieza.</span>

      {#each extras as id (id)}
        {@const f = fotos.find((x) => x.productoId === id)}
        <span class="flex min-w-0 items-center gap-1 text-detalle" data-testid="whatsapp-foto-extra">
          <span class="min-w-0 flex-1 truncate">Foto: {f?.nombre ?? '…'}{f && f.fotoUrl === null ? ' (sin foto)' : ''}</span>
          <Boton variante="fantasma" tamano="renglon" soloIcono icono="cerrar" nombre="Sacar la foto" onclick={() => sacarFoto(id)} />
        </span>
      {/each}
      {#if buscando}
        <BuscarProductoOferta {productosApi} onElegir={sumarFoto} etiqueta="Código o nombre" testid="whatsapp-buscar-foto" />
      {:else}
        <Boton tamano="chico" class="mt-1" disabled={!lista || extras.length >= MAXIMO} data-testid="whatsapp-otra-foto" onclick={() => (buscando = true)}>+ Otra foto del catálogo</Boton>
      {/if}
    </div>

    <div class="flex w-72.5 shrink-0 flex-col items-center gap-2">
      {#if estado.carga === 'cargando'}
        <Cargando class="py-8 text-center text-texto" role="status" data-testid="publicar-cargando" />
      {/if}
      <!-- svelte-ignore a11y_no_interactive_element_to_noninteractive_role -->
      <canvas
        bind:this={canvas}
        width="1080"
        height="1080"
        role="img"
        aria-label="Vista previa"
        data-testid="publicar-canvas"
        class="h-auto max-w-full rounded-bloque {lista ? 'block' : 'hidden'} {formato === 'posteo' ? 'w-72.5' : 'w-52'}"
      ></canvas>
    </div>

    <div class="flex min-w-72.5 flex-1 flex-col gap-1.5">
      <span class={ROTULO}>Formato</span>
      <FilaBotones opciones={formatos} elegido={formato} onElegir={elegirFormato} etiqueta="Formato" estirar testid="publicar-formato" />
      <div class="mt-1 flex items-center gap-2">
        <label for="publicar-texto" class={ROTULO}>Texto</label>
        <span class="flex-1"></span>
        {#if cupo}<span class="num text-detalle text-tinta-suave" data-testid="publicar-cupo">Lecturas de hoy: {cupo.usados} de {cupo.total}</span>{/if}
      </div>
      <textarea
        id="publicar-texto"
        bind:value={texto}
        data-testid="publicar-texto"
        rows="6"
        disabled={!lista}
        class="num resize-none rounded-control border border-borde-control bg-superficie px-2.5 py-2 text-control leading-normal text-tinta disabled:bg-fondo"
        oninput={() => control?.textoCambio()}
      ></textarea>
      <div class="flex items-center gap-2">
        <Boton data-testid="whatsapp-ia" disabled={!lista || pensando || sinInternet} onclick={proponer}>{pensando ? 'Pensando el texto…' : 'Proponer el texto con IA'}</Boton>
        <span class="min-w-0 text-minimo text-tinta-suave">{sinInternet ? 'Sin internet no se puede pedir el texto.' : 'Pide el PIN del Dueño. Cada pedido gasta una lectura de hoy.'}</span>
      </div>
      {#if errorIA}<Aviso tipo="error" titulo={errorIA} rol="alert" testid="whatsapp-ia-error" />{/if}
      <!-- P-WhatsApp: el aviso de red va en la columna derecha, debajo del botón de la IA. -->
      {#if avisoDeRed}
        <Aviso tipo="sin-internet" titulo="Sin internet no se abre WhatsApp Web." texto="Copiar la imagen y el texto anda igual." testid="publicar-aviso" />
      {/if}
    </div>
  </div>

  {#snippet pie()}
    <span class="min-w-0 flex-1 text-detalle text-tinta-suave">
      {#if publicada}<Estado tono="listo" texto={textoPublicada(publicada)} testid="publicar-publicada" />{:else}El sistema no manda nada solo: vos lo pegás en WhatsApp.{/if}
    </span>
    <Boton disabled={!lista} aria-live="polite" icono={estado.imagenCopiada ? 'listo' : undefined} data-testid="publicar-copiar-imagen" onclick={() => void control?.copiarImagen()}>{estado.imagenCopiada ? 'Imagen copiada' : 'Copiar la imagen'}</Boton>
    <Boton disabled={!lista} aria-live="polite" icono={estado.textoCopiado ? 'listo' : undefined} data-testid="publicar-copiar-texto" onclick={() => void control?.copiarTexto(texto)}>{estado.textoCopiado ? 'Texto copiado' : 'Copiar el texto'}</Boton>
    {#if lista && !sinInternet}
      <Boton variante="principal" href="https://web.whatsapp.com" target="_blank" {...{ rel: 'noopener noreferrer' }} data-testid="publicar-whatsapp" onclick={() => void alAbrirWhatsApp()}>Abrir WhatsApp Web</Boton>
    {:else}
      <Boton variante="principal" disabled role="link" aria-disabled="true" data-testid="publicar-whatsapp">Abrir WhatsApp Web</Boton>
    {/if}
  {/snippet}
</Ventana>

{#if pidiendoPin}
  <ModalPIN
    motivo={{ para: 'Para pedir', que: 'el texto a la IA' }}
    accion={async (pin) => {
      if (pin !== '') await operador.cambiar(operador.estado.usuarioId ?? 0, pin)
      await pedirTexto()
    }}
    alTerminar={(r) => {
      pidiendoPin = false
      if (r.error) errorIA = r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO
    }}
  />
{/if}
