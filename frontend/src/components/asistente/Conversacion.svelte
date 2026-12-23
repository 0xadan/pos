<script lang="ts">
  // Área de conversación del Asistente (dibujos AsistenteVacio, Respondiendo, Respuesta): vacío con los 4 ejemplos,
  // la pregunta a la derecha, la respuesta en tarjeta (texto plano, nunca HTML), los datos usados y los avisos.
  // Baja sola al final cuando llega algo nuevo.
  import { tick } from 'svelte'
  import { EJEMPLOS } from '../../lib/asistente'
  import type { AccionesBorrador } from '../../lib/asistente'
  import type { EstadoCompra, MensajeVista } from '../../lib/asistenteVista'
  import { crearClienteConfiguracionPaneles, mensajePendiente } from '../../lib/configuracionPanelesApi'
  import { PENDIENTE } from '../../lib/pendientesGestion'
  import DatosUsados from './DatosUsados.svelte'
  import TarjetasBorrador from './TarjetasBorrador.svelte'

  interface Props {
    mensajes: MensajeVista[]
    pendiente: string | null
    cargando: boolean
    /** Sin consulta elegida ni escrita: se muestran los ejemplos. */
    vacio: boolean
    ejemplosActivos: boolean
    onEjemplo: (t: string) => void
    /** Para poner el nombre del proveedor bajo la pregunta que llevó una boleta (RF-83). */
    proveedores?: Array<{ id: number; nombre: string }>
    /** La boleta de la pregunta que se está respondiendo. */
    adjuntoPendiente?: { proveedorId: number | null } | null
    /** Estado de cada compra a revisar y lo que hace cada botón de las tarjetas de borrador (RF-83). */
    compras?: Record<number, EstadoCompra>
    acciones?: AccionesBorrador
  }
  let { mensajes, pendiente, cargando, vacio, ejemplosActivos, onEjemplo, proveedores = [], adjuntoPendiente = null, compras = {}, acciones }: Props = $props()

  // Lienzo 64be (ConfAsistRespuesta): «Armar oferta con estos» todavía no tiene backend (docs/tareas/BACKEND-PENDIENTE.md).
  const paneles = crearClienteConfiguracionPaneles()
  let avisoPendiente = $state('')
  async function armarOferta(): Promise<void> {
    avisoPendiente = ''
    try {
      await paneles.armarOfertaConEstos()
    } catch (e) {
      avisoPendiente = mensajePendiente(e)
    }
  }
  const BOTON_RESPUESTA = 'inline-flex h-[2.75em] items-center justify-center rounded-[0.5em] border border-borde bg-white px-[0.875em] text-[0.875em] font-semibold whitespace-nowrap text-tinta no-underline hover:bg-suave'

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

  function leyendaBoleta(proveedorId: number | null): string {
    const nombre = proveedorId === null ? undefined : proveedores.find((p) => p.id === proveedorId)?.nombre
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
</script>

<div bind:this={area} aria-label="Conversación" class="flex min-h-0 flex-1 flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]" data-testid="asistente-conversacion">
  {#if cargando}
    <div class="m-auto text-tinta-2" role="status">Cargando…</div>
  {:else if vacio && mensajes.length === 0 && pendiente === null}
    <div class="m-auto flex w-full max-w-[45em] flex-col gap-[1em]" data-testid="asistente-vacio">
      <div class="flex items-center justify-center gap-[0.5em] text-tinta-suave">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 12a8 8 0 0 1-11.6 7.1L4 20l1-4.6A8 8 0 1 1 21 12Z" /></svg>
        <span>Escribí tu consulta o tocá un ejemplo</span>
      </div>
      <div class="grid grid-cols-2 gap-[0.75em]">
        {#each EJEMPLOS as ej (ej)}
          <button
            type="button"
            disabled={!ejemplosActivos}
            class="min-h-[3.5em] rounded-[0.75em] border border-borde bg-white px-[1em] py-[0.5em] text-left text-[0.9375em] font-semibold text-tinta hover:bg-suave disabled:opacity-60"
            data-testid="asistente-ejemplo"
            onclick={() => onEjemplo(ej)}>{ej}</button
          >
        {/each}
      </div>
    </div>
  {:else}
    {#snippet pregunta(texto: string, boleta: { proveedorId: number | null } | null)}
      <div class="flex max-w-[40em] shrink-0 flex-col items-end gap-[0.125em] self-end rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]" data-testid="asistente-pregunta">
        <span class="font-semibold whitespace-pre-line">{texto}</span>
        {#if boleta}
          <span class="flex items-center gap-[0.375em] text-[0.875em] text-tinta-2" data-testid="asistente-pregunta-boleta">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8Z" /><path d="M14 3v5h5" /><path d="M9 13h6M9 17h6" /></svg>
            {leyendaBoleta(boleta.proveedorId)}
          </span>
        {/if}
      </div>
    {/snippet}
    {#each mensajes as m, i (m.clave)}
      {#if m.rol === 'DUENO'}
        {@render pregunta(m.texto, m.adjunto ? { proveedorId: m.adjunto.proveedorId } : null)}
      {:else if m.rol === 'ASISTENTE'}
        <div class="max-w-[47.5em] shrink-0 self-start rounded-[0.75em] border border-borde border-l-[0.25em] border-l-marca bg-white px-[1.125em] py-[0.875em] leading-normal whitespace-pre-line tabular-nums" data-testid="asistente-respuesta">{m.texto}</div>
        <TarjetasBorrador borradores={m.borradores} {compras} proveedor={proveedorDe(i)} {...acciones ?? sinAcciones} />
        <!-- «Ver en Informes» y «Imprimir sus etiquetas» llevaban a la pantalla sin la lista de la respuesta, y «Armar oferta con estos»
             no tiene backend (BACKEND-PENDIENTE.md): los tres se ven recién cuando llegue la ida con contexto. -->
        {#if PENDIENTE.asistenteArmarOferta}
          <div class="flex shrink-0 flex-wrap gap-[0.5em]" data-testid="asistente-acciones-respuesta">
            <a class={BOTON_RESPUESTA} href="#/informes/ventas">Ver en Informes</a>
            <a class={BOTON_RESPUESTA} href="#/etiquetas">Imprimir sus etiquetas</a>
            <button type="button" class={BOTON_RESPUESTA} onclick={() => void armarOferta()}>Armar oferta con estos</button>
          </div>
          {#if avisoPendiente}<p class="m-0 shrink-0 self-start rounded-[0.5em] bg-aviso-fondo px-[0.75em] py-[0.375em] text-[0.875em] font-bold text-aviso-texto" role="status" data-testid="asistente-pendiente">{avisoPendiente}</p>{/if}
        {/if}
        <DatosUsados pasos={m.pasos} />
      {:else}
        <TarjetasBorrador borradores={m.borradores} {compras} proveedor={proveedorDe(i)} {...acciones ?? sinAcciones} />
        <DatosUsados pasos={m.pasos} abierto={m.estado === 'CORTADO_PASOS'} />
      {/if}
    {/each}
    {#if pendiente !== null}
      {@render pregunta(pendiente, adjuntoPendiente)}
      <div class="shrink-0 self-start rounded-[0.75em] border border-borde bg-white px-[1.125em] py-[0.875em] text-tinta-suave" role="status" data-testid="asistente-respondiendo">… El asistente está respondiendo…</div>
    {/if}
  {/if}
</div>
