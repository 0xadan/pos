<script lang="ts">
  // La conversación (H-Asistente, H-Boleta-y-respondiendo): la pregunta a la derecha en azul; debajo, qué datos usó,
  // la respuesta (texto con negritas y saltos, nunca HTML del modelo) y los borradores. Baja sola al final cuando llega algo nuevo.
  import { tick, type Snippet } from 'svelte'
  import { trozosConNegrita, type AccionesBorrador } from '../../lib/asistente'
  import type { EstadoCompra, MensajeVista } from '../../lib/asistenteVista'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import DatosUsados from './DatosUsados.svelte'
  import TarjetasBorrador from './TarjetasBorrador.svelte'
  import Borrador from './Borrador.svelte'

  /** La oferta armada con «Armar una oferta con estos», por respuesta. */
  export interface OfertaArmada {
    ofertaId: number
    productos: number
  }

  interface Props {
    mensajes: MensajeVista[]
    pendiente: string | null
    cargando: boolean
    proveedores?: Array<{ id: number; nombre: string }>
    /** La boleta de la pregunta que se está respondiendo. */
    adjuntoPendiente?: { proveedorId: number | null; nombre?: string } | null
    compras?: Record<number, EstadoCompra>
    acciones?: AccionesBorrador
    /** «paso 2 de 6»; sin paso todavía (no corrió ninguna función), solo «Buscando en tus datos…». */
    paso?: number | null
    maxPasos?: number | null
    buscando?: string | null
    onCancelar?: () => void
    cancelando?: boolean
    /** Lecturas de boletas que quedan hoy; null sin dato. */
    lecturasRestantes?: number | null
    onArmarOferta?: (clave: string, productoIds: number[]) => void
    armadas?: Record<string, OfertaArmada>
    errorOferta?: { clave: string; texto: string } | null
    armando?: boolean
    /** El aviso de una respuesta que no llegó, al final. */
    aviso?: Snippet
    /** Sin consulta elegida ni escrita. */
    vacio?: boolean
  }
  let {
    mensajes,
    pendiente,
    cargando,
    proveedores = [],
    adjuntoPendiente = null,
    compras = {},
    acciones,
    paso = null,
    maxPasos = null,
    buscando = null,
    onCancelar = () => {},
    cancelando = false,
    lecturasRestantes = null,
    onArmarOferta = () => {},
    armadas = {},
    errorOferta = null,
    armando = false,
    aviso,
    vacio = false,
  }: Props = $props()

  const SIN_ACCION = () => {}
  const sinAcciones: AccionesBorrador = {
    onVerEtiquetas: SIN_ACCION, onVerImagen: SIN_ACCION, onCartel: SIN_ACCION, onRevisarOferta: SIN_ACCION, onRevisarCompra: SIN_ACCION,
    onVerCompra: SIN_ACCION, onLeerBoleta: SIN_ACCION, onVerPedido: SIN_ACCION, onComprobarCompra: SIN_ACCION,
  }
  /** El proveedor de la boleta que acompañó la pregunta anterior a la respuesta `i`. */
  function proveedorDe(i: number): string {
    const previo = mensajes[i - 1]
    const id = previo?.rol === 'DUENO' ? previo.adjunto?.proveedorId : undefined
    return id === undefined ? '' : (proveedores.find((p) => p.id === id)?.nombre ?? '')
  }
  const leyoBoleta = (m: MensajeVista): boolean => m.pasos.some((p) => p.herramienta === 'cargar_boleta' && p.estado === 'OK')
  const textoBoleta = $derived(
    `Leyó la boleta. Te quedan ${lecturasRestantes ?? '—'} lecturas de boletas hoy.`,
  )

  function leyendaBoleta(a: { proveedorId: number | null; nombre?: string }): string {
    if (a.nombre) return a.nombre
    const nombre = a.proveedorId === null ? undefined : proveedores.find((p) => p.id === a.proveedorId)?.nombre
    return nombre ? `Boleta · ${nombre}` : 'Boleta'
  }

  let area: HTMLDivElement | undefined = $state()
  $effect(() => {
    void mensajes.length
    void pendiente
    void tick().then(() => {
      if (area) area.scrollTop = area.scrollHeight
    })
  })

  const BURBUJA = 'max-w-[78%] shrink-0 rounded-bloque px-3 py-2.25 text-control leading-[1.45] whitespace-pre-line'
</script>

<div bind:this={area} aria-label="Conversación" role="log" class="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto" data-testid="asistente-conversacion">
  {#if cargando}
    <div class="m-auto text-tinta-suave" role="status">Cargando…</div>
  {:else if vacio && mensajes.length === 0 && pendiente === null}
    <div class="m-auto text-center text-tinta-suave" data-testid="asistente-vacio">Escribí tu consulta o tocá una de «Para probar».</div>
  {:else}
    {#snippet pregunta(texto: string, boleta: { proveedorId: number | null; nombre?: string } | null)}
      <div class="{BURBUJA} self-end bg-azul text-white" data-testid="asistente-pregunta">
        {#if boleta}
          <span class="flex items-center gap-2" data-testid="asistente-pregunta-boleta"><Icono nombre="impresora" tamano={16} />{leyendaBoleta(boleta)}</span>
        {/if}
        {texto}
      </div>
    {/snippet}
    {#each mensajes as m, i (m.clave)}
      {#if m.rol === 'DUENO'}
        {@render pregunta(m.texto, m.adjunto)}
      {:else}
        <DatosUsados pasos={m.pasos} abierto={m.estado === 'CORTADO_PASOS'} texto={leyoBoleta(m) ? textoBoleta : undefined} />
        {#if m.rol === 'ASISTENTE'}
          {@const ids = m.productoIds ?? []}
          {@const armada = armadas[m.clave]}
          <div class="{BURBUJA} self-start border border-info-borde bg-azul-muy-claro" data-testid="asistente-respuesta">{#each trozosConNegrita(m.texto) as t, j (j)}{#if t.negrita}<b>{t.texto}</b>{:else}{t.texto}{/if}{/each}{#if ids.length > 0 && armada === undefined}<div class="mt-2" data-testid="asistente-acciones-respuesta"><Boton tamano="chico" class="h-8!" disabled={armando} data-testid="asistente-armar-oferta" onclick={() => onArmarOferta(m.clave, ids)}>Armar una oferta con estos</Boton></div>{/if}{#if errorOferta?.clave === m.clave}<div class="mt-1 font-semibold text-error" role="alert" data-testid="asistente-oferta-error">{errorOferta.texto}</div>{/if}</div>
        {/if}
        <TarjetasBorrador borradores={m.borradores} {compras} proveedor={proveedorDe(i)} {...acciones ?? sinAcciones} />
        {#if armadas[m.clave]}
          {@const a = armadas[m.clave]!}
          <Borrador tipo="OFERTA" titulo="Oferta · {a.productos} {a.productos === 1 ? 'producto' : 'productos'}" detalle="Queda apagada en Ofertas: el precio y las fechas los ponés vos.">
            {#snippet boton()}
              <Boton tamano="encabezado" data-testid="asistente-oferta-revisar" onclick={() => (acciones ?? sinAcciones).onRevisarOferta(a.ofertaId)}>Abrir la oferta</Boton>
            {/snippet}
          </Borrador>
        {/if}
      {/if}
    {/each}
    {#if pendiente !== null}
      {@render pregunta(pendiente, adjuntoPendiente)}
      <div class="flex shrink-0 items-center gap-2.5 self-start text-control text-tinta-suave" role="status" data-testid="asistente-respondiendo">
        <span aria-hidden="true" class="size-3.5 animate-spin rounded-full border-2 border-azul border-r-transparent motion-reduce:animate-none"></span>
        Buscando en tus {buscando ?? 'datos'}…{paso === null ? '' : ` paso ${paso} de ${maxPasos ?? '—'}`}
        <Boton tamano="renglon" data-testid="asistente-cancelar" disabled={cancelando} onclick={onCancelar}>{cancelando ? 'Cancelando…' : 'Cancelar'}</Boton>
      </div>
    {/if}
    {#if aviso}{@render aviso()}{/if}
  {/if}
</div>
