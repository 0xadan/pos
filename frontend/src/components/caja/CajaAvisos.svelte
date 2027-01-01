<script lang="ts">
  // Avisos de la caja (C-Errores): de a uno, el más urgente (QR > QR de una deuda > error de código > transferencia de un ticket > impresora > transferencia de una cuenta > cuotas distintas > tope > reimpresión >
  // informativos > oferta > tope > nota del turno > conviene un retiro, lib/avisosCaja); «Ver N avisos más» muestra el resto. Es la única zona de avisos de la caja
  // (auditoría U-002): el error del ticket, lo que falta devolver y la oferta van acá. Con un modal abierto solo flotan los avisos del QR (como antes). Solo
  // presentación: ningún control toma el foco (RN-15).
  import { untrack } from 'svelte'
  import AvisoImpresora from '../AvisoImpresora.svelte'
  import Aviso_ from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import AvisoTope from '../AvisoTope.svelte'
  import AvisoNota from './AvisoNota.svelte'
  import AvisoTicketEnEspera from './AvisoTicketEnEspera.svelte'
  import TarjetaCruzada from './TarjetaCruzada.svelte'
  import type { CobroRecibido, TicketEsperando } from '../../lib/cobrosRecibidos'
  import Icono from '../base/Icono.svelte'
  import { principal, textoVerLos } from '../../lib/salud'
  import type { Aviso } from '../../lib/saludApi'
  import type { EsperaCuenta } from '../../lib/clientesApi'
  import { textoAnotadosA, type CobroIntegradoCC, type DecisionTardio } from '../../lib/cobroIntegradoCC'
  import { formatearPantalla } from '../../lib/dinero'
  import type { NotaTurno } from '../../lib/notasTurno'
  import { TEXTO_SIN_PERMISO } from '../../lib/operador'
  import { repartoAvisos, type TipoAviso } from '../../lib/avisosCaja'
  import { claveDescarteRecordatorio } from '../../lib/topeVista'
  import type { AvisoCuotas, PagoSinCobrar, PagoSinVenta } from '../../lib/cobroQR'
  import type { AvisoImpresora as AvisoImp, ObjetoImpresora } from '../../lib/impresora'
  import type { ResumenTope } from '../../lib/topeApi'
  import type { AvisoBueno } from '../../stores/modalesCaja.svelte'

  let {
    modalAbierto,
    codigoInexistente,
    errorTicket = null,
    devoluciones = null,
    onVerDevoluciones,
    oferta = null,
    onAgregarOferta,
    onCerrarOferta,
    onOfertaALaVista,
    avisosImpresora,
    qrPagados,
    qrSinVenta,
    qrNoCobrado,
    avisosTicket = [],
    ocupaOtroTicket = () => false,
    ticketDeshabilitado = false,
    onRetomarTicket,
    onCerrarTicket,
    avisosCuenta = [],
    onAbrirCuenta,
    onCerrarCuenta,
    avisosCuentaQR = [],
    resolviendoCuentaQR = false,
    onResolverCuentaQR,
    onEntendidoCuentaQR,
    avisosCuotas = [],
    ventaAbiertaId = null,
    onVerVentaCuotas,
    onCerrarCuotas,
    resumenTope,
    turnoId,
    mensajeReimpresion,
    avisoCaja,
    avisoBueno = null,
    sinPermiso = false,
    nota = null,
    convieneRetiro = false,
    onHacerRetiro,
    onCerrarRetiro,
    avisosSalud = [],
    onVerAvisosSalud,
    onCerrarSalud,
    onCambiarOperador,
    onCerrarSinPermiso,
    onCrearProducto,
    onDescartarCodigo,
    onCerrarImpresora,
    onEntendidoQR,
    onCerrarNoCobrado,
    onCerrarAvisoCaja,
    onHechaNota,
    onVerNotas,
    onCerrarNota,
    onCerrarErrorNota,
  }: {
    modalAbierto: boolean
    codigoInexistente: string | null
    /** Error de lo último que se hizo con el ticket. */
    errorTicket?: string | null
    /** «Falta devolver $X de un cobro.» (ADR 0094). */
    devoluciones?: string | null
    onVerDevoluciones?: () => void
    /** Oferta sugerida (RF-84): gana sobre los avisos del sistema. */
    oferta?: { texto: string; faltaUna: boolean; agregable?: boolean; bloqueada: boolean } | null
    onAgregarOferta?: () => void
    onCerrarOferta?: () => void
    /** La oferta está dibujada (no detrás de otro aviso). */
    onOfertaALaVista?: () => void
    avisosImpresora: Record<ObjetoImpresora, AvisoImp | null>
    qrPagados: PagoSinCobrar[]
    qrSinVenta: PagoSinVenta[]
    qrNoCobrado: string | null
    /** Transferencias que coinciden con un ticket sin cobrar (ADR 0113): un aviso cada una. */
    avisosTicket?: readonly CobroRecibido[]
    ocupaOtroTicket?: (t: TicketEsperando) => boolean
    ticketDeshabilitado?: boolean
    onRetomarTicket?: (cobroId: number, t: TicketEsperando) => void
    onCerrarTicket?: (cobroId: number) => void
    /** Transferencias que llegaron para un cobro de cuenta sin confirmar (ADR 0102): un aviso cada una. */
    avisosCuenta?: readonly EsperaCuenta[]
    onAbrirCuenta?: (clienteId: number) => void
    onCerrarCuenta?: (esperaId: number) => void
    /** Pagos con QR de una deuda que llegaron tarde (lámina 0131-6) o que no se pudieron confirmar. Fijos: sin ✕. */
    avisosCuentaQR?: readonly CobroIntegradoCC[]
    resolviendoCuentaQR?: boolean
    onResolverCuentaQR?: (c: CobroIntegradoCC, d: DecisionTardio) => void
    onEntendidoCuentaQR?: (c: CobroIntegradoCC) => void
    /** Cobros con el Point pagados en otras cuotas que las elegidas (RF-53, lámina 0127-2): uno cada uno, hasta cerrarlo. */
    avisosCuotas?: readonly AvisoCuotas[]
    /** El ticket en pantalla: mientras falte cobrar una parte, esa venta todavía no se puede ver. */
    ventaAbiertaId?: number | null
    onVerVentaCuotas?: (ventaId: number) => void
    onCerrarCuotas?: (intentoId: number) => void
    resumenTope: ResumenTope | null
    turnoId: number | null
    mensajeReimpresion: { texto: string; error: boolean } | null
    avisoCaja: string | null
    /** El aviso de la caja es una buena noticia: va en azul (lámina 0128-2) o, si es algo que ya se hizo, en verde. */
    avisoBueno?: AvisoBueno | null
    /** 403 `sin_permiso` (RN-21): aviso rojo del dibujo CajaSinPermiso. */
    sinPermiso?: boolean
    /** Nota para el turno (T-PC4-08): solo cuando se presenta como banda; la última en prioridad. */
    nota?: { notas: NotaTurno[]; error: string | null } | null
    /** «Conviene hacer un retiro.» (RF-20, lámina 0135-1): solo con el Dueño verificado y sin cobro abierto. */
    convieneRetiro?: boolean
    onHacerRetiro?: () => void
    onCerrarRetiro?: () => void
    /** Avisos de salud (RF-75; T-PC4-04): la banda solo se dibuja si no hay otro candidato (decisión 4 del Dueño), salvo los del tope y del retiro, que nunca la tapan. */
    avisosSalud?: readonly Aviso[]
    onVerAvisosSalud?: () => void
    onCerrarSalud?: () => void
    onCambiarOperador?: () => void
    onCerrarSinPermiso?: () => void
    onCrearProducto: () => void
    onDescartarCodigo: () => void
    onCerrarImpresora: (objeto: ObjetoImpresora) => void
    onEntendidoQR: (intentoId: number) => void
    onCerrarNoCobrado: () => void
    onCerrarAvisoCaja: () => void
    onHechaNota?: (id: number) => void
    onVerNotas?: () => void
    onCerrarNota?: () => void
    onCerrarErrorNota?: () => void
  } = $props()

  // Recordatorio de tope (RF-70): se descarta con «Entendido» por turno y vencimiento; no se muestra hasta
  // conocer el turno y la clave se fija una sola vez.
  let claveTope = $state<string | null>(null)
  let topeDescartado = $state(true)
  $effect(() => {
    if (claveTope === null && turnoId !== null && resumenTope?.recordatorio) {
      claveTope = claveDescarteRecordatorio(turnoId, resumenTope.recordatorio.vence)
      topeDescartado = leerDescarte(claveTope)
    }
  })
  function leerDescarte(k: string): boolean {
    try {
      return localStorage.getItem(k) === '1'
    } catch {
      return false
    }
  }
  function topeEntendido(): void {
    topeDescartado = true
    if (claveTope === null) return
    try {
      localStorage.setItem(claveTope, '1')
    } catch {
      // Sin almacenamiento: se cierra igual hasta recargar.
    }
  }
  const topeActivo = $derived(!!resumenTope?.recordatorio && claveTope !== null && !topeDescartado)

  const hayQR = $derived(qrPagados.length > 0 || qrSinVenta.length > 0 || qrNoCobrado !== null)
  const hayImpresora = $derived(Object.values(avisosImpresora).some((a) => a !== null))
  // El QR (plata cobrada sin ticket) es lo más prioritario: nada lo tapa.
  type Candidato = { tipo: TipoAviso; cobro?: CobroRecibido; cuenta?: EsperaCuenta; cuentaQR?: CobroIntegradoCC; cuotas?: AvisoCuotas }
  const candidatos = $derived.by(() => {
    const l: Candidato[] = []
    if (errorTicket) l.push({ tipo: 'error' })
    if (codigoInexistente) l.push({ tipo: 'codigo' })
    for (const c of avisosTicket) l.push({ tipo: 'ticket', cobro: c })
    for (const e of avisosCuenta) l.push({ tipo: 'cuenta', cuenta: e })
    for (const c of avisosCuentaQR) l.push({ tipo: 'cuentaQR', cuentaQR: c })
    for (const a of avisosCuotas) l.push({ tipo: 'cuotas', cuotas: a })
    if (hayImpresora) l.push({ tipo: 'impresora' })
    if (hayQR) l.push({ tipo: 'qr' })
    if (devoluciones) l.push({ tipo: 'devoluciones' })
    if (oferta) l.push({ tipo: 'oferta' })
    if (topeActivo) l.push({ tipo: 'tope' })
    if (mensajeReimpresion) l.push({ tipo: 'reimpresion' })
    if (avisoCaja || sinPermiso) l.push({ tipo: 'informativo' })
    if (nota && nota.notas.length > 0) l.push({ tipo: 'nota' })
    if (convieneRetiro) l.push({ tipo: 'retiro' })
    return l
  })
  // «Ver N avisos más»: se muestran todos, apilados, en orden de prioridad.
  let verTodos = $state(false)
  const saludHay = $derived(principal(avisosSalud))
  const reparto = $derived(repartoAvisos(candidatos, { haySalud: saludHay !== null, verTodos }))
  const actual = $derived(reparto.principal)
  const saludPrincipal = $derived(reparto.salud === 'banda' ? saludHay : null)
  // «Ver N avisos más» cuenta avisos, no renglones: el del sistema tapado vale por todos los que junta.
  const ocultos = $derived(reparto.ocultos + (reparto.salud === 'oculta' ? Math.max(0, avisosSalud.length - 1) : 0))
  const visibles = $derived(reparto.visibles)
  // La oferta cuenta como mostrada recién cuando se ve (RF-84), no si quedó detrás de otro aviso.
  $effect(() => {
    void oferta
    if (reparto.ofertaALaVista) untrack(() => onOfertaALaVista?.())
  })
  const NOMBRE_AVISO: Record<string, string> = {
    error: 'error del ticket',
    codigo: 'código inexistente',
    devoluciones: 'falta devolver',
    oferta: 'oferta',
    ticket: 'transferencia',
    cuenta: 'transferencia de una cuenta',
    cuentaQR: 'pago QR de una cuenta',
    cuotas: 'cuotas distintas',
    impresora: 'impresora',
    qr: 'cobro QR',
    tope: 'tope',
    reimpresion: 'reimpresión',
    informativo: 'informativo',
    nota: 'nota del turno',
    retiro: 'conviene un retiro',
  }
  $effect(() => {
    if (ocultos === 0) verTodos = false
  })
  /** Si lo único tapado son avisos del sistema (dos o más), se abre su lista de una. */
  function alTocarOcultos(): void {
    if (!verTodos && reparto.salud === 'oculta' && reparto.tiposOcultos.length === 0 && avisosSalud.length >= 2 && onVerAvisosSalud) onVerAvisosSalud()
    else verTodos = !verTodos
  }
  const otrosDeSalud = $derived(saludHay === null ? [] : avisosSalud.filter((a) => a !== saludHay))
  const textoOcultos = $derived.by(() => {
    const tipos = reparto.tiposOcultos.map((t) => NOMBRE_AVISO[t] ?? t)
    if (reparto.salud === 'oculta') tipos.push('cómo está el sistema')
    return `${ocultos} ${ocultos === 1 ? 'aviso oculto' : 'avisos ocultos'}: ${tipos.join(', ')}`
  })
  const flotante = $derived(modalAbierto && hayQR && actual === 'qr')
</script>

{#snippet cerrar(onclick: () => void, atajo?: string)}
  <Boton variante="fantasma" tamano="chico" sinFoco soloIcono icono="cerrar" nombre="Cerrar aviso" {atajo} {onclick} />
{/snippet}

{#snippet aviso({ tipo, cobro, cuenta, cuentaQR, cuotas }: Candidato)}
  {#if tipo === 'ticket' && cobro}
    <AvisoTicketEnEspera
      {cobro}
      ocupaOtro={ocupaOtroTicket}
      deshabilitado={ticketDeshabilitado}
      onRetomar={(t) => onRetomarTicket?.(cobro.id, t)}
      onCerrar={() => onCerrarTicket?.(cobro.id)}
    />
  {:else if tipo === 'cuenta' && cuenta}
    <Aviso_ tipo="atencion" testid="aviso-cuenta-transferencia" titulo="Llegó una transferencia para la cuenta de {cuenta.clienteNombre}: confirmala." texto="{formatearPantalla(cuenta.montoCentavos)}.">
      {#snippet acciones()}
        <Boton tamano="chico" sinFoco data-testid="aviso-cuenta-abrir" disabled={modalAbierto} onclick={() => onAbrirCuenta?.(cuenta.clienteId)}>Abrir el cobro</Boton>
        {@render cerrar(() => onCerrarCuenta?.(cuenta.esperaId))}
      {/snippet}
    </Aviso_>
  {:else if tipo === 'cuentaQR' && cuentaQR && cuentaQR.tardio === 'PENDIENTE'}
    <Aviso_ tipo="atencion" testid="aviso-pago-tardio" titulo={cuentaQR.mensaje} texto={textoAnotadosA(cuentaQR.anotadosA)}>
      <span class="mt-1.5 flex flex-wrap gap-2">
        {#each cuentaQR.anotadosA as p (p.pagoId)}
          <Boton tamano="chico" sinFoco data-testid="aviso-tardio-unir" disabled={modalAbierto || resolviendoCuentaQR} onclick={() => onResolverCuentaQR?.(cuentaQR, p)}>Es el cobro de {p.clienteNombre}</Boton>
        {/each}
        <Boton tamano="chico" sinFoco data-testid="aviso-tardio-anotar" disabled={modalAbierto || resolviendoCuentaQR} onclick={() => onResolverCuentaQR?.(cuentaQR, 'anotar')}>Anotarlo en su cuenta</Boton>
        <Boton tamano="chico" sinFoco data-testid="aviso-tardio-devuelto" disabled={modalAbierto || resolviendoCuentaQR} onclick={() => onResolverCuentaQR?.(cuentaQR, 'devuelto')}>Lo devolví en Mercado Pago</Boton>
      </span>
    </Aviso_>
  {:else if tipo === 'cuentaQR' && cuentaQR}
    <Aviso_ tipo="error" rol="alert" testid="aviso-cuenta-sin-confirmar" titulo={cuentaQR.mensaje} texto="Era de la cuenta de {cuentaQR.clienteNombre}.">
      {#snippet acciones()}<Boton tamano="chico" sinFoco disabled={resolviendoCuentaQR} onclick={() => onEntendidoCuentaQR?.(cuentaQR)}>Entendido</Boton>{/snippet}
    </Aviso_>
  {:else if tipo === 'cuotas' && cuotas}
    <Aviso_ tipo="atencion" testid="aviso-cuotas-distintas" titulo={cuotas.mensaje} texto={cuotas.detalle}>
      {#snippet acciones()}
        {#if cuotas.ventaId !== ventaAbiertaId}
          <Boton tamano="chico" sinFoco data-testid="aviso-cuotas-ver" disabled={modalAbierto} onclick={() => onVerVentaCuotas?.(cuotas.ventaId)}>Ver la venta</Boton>
        {/if}
        {@render cerrar(() => onCerrarCuotas?.(cuotas.intentoId))}
      {/snippet}
    </Aviso_>
  {:else if tipo === 'error' && errorTicket}
    <Aviso_ tipo="error" rol="alert" testid="aviso-ticket-error" titulo={errorTicket} />
  {:else if tipo === 'devoluciones' && devoluciones}
    <Aviso_ tipo="atencion" rol="alert" testid="aviso-devoluciones-pendientes" titulo={devoluciones}>
      {#snippet acciones()}<Boton tamano="chico" sinFoco onclick={() => onVerDevoluciones?.()}>Ver</Boton>{/snippet}
    </Aviso_>
  {:else if tipo === 'oferta' && oferta}
    <TarjetaCruzada texto={oferta.texto} faltaUna={oferta.faltaUna} agregable={oferta.agregable ?? true} bloqueada={oferta.bloqueada} onAgregar={() => onAgregarOferta?.()} onCerrar={() => onCerrarOferta?.()} />
  {:else if tipo === 'codigo'}
    <Aviso_ tipo="error" rol="alert" testid="aviso-codigo-inexistente" titulo="No encontramos el código {codigoInexistente}.">
      {#snippet acciones()}
        <Boton tamano="chico" sinFoco atajo="Enter" onclick={onCrearProducto}>Crear producto</Boton>
        {@render cerrar(onDescartarCodigo)}
      {/snippet}
    </Aviso_>
  {:else if tipo === 'impresora'}
    <AvisoImpresora avisos={avisosImpresora} onCerrar={onCerrarImpresora} />
  {:else if tipo === 'qr'}
    {#each qrPagados as p (p.ventaId)}
      <Aviso_ tipo="atencion" rol="alert" testid="aviso-qr-pagado" titulo="{p.mensaje} (ticket #{p.numeroTicket})" />
    {/each}
    {#each qrSinVenta as p (p.intentoId)}
      <Aviso_ tipo="error" rol="alert" testid="aviso-qr-sin-venta" titulo="{p.mensaje} (ticket #{p.numeroTicket})">
        {#snippet acciones()}<Boton tamano="chico" sinFoco onclick={() => onEntendidoQR(p.intentoId)}>Entendido</Boton>{/snippet}
      </Aviso_>
    {/each}
    {#if qrNoCobrado}
      <Aviso_ tipo="error" rol="alert" testid="aviso-qr-no-cobrado" titulo={qrNoCobrado}>
        {#snippet acciones()}{@render cerrar(onCerrarNoCobrado)}{/snippet}
      </Aviso_>
    {/if}
  {:else if tipo === 'tope' && resumenTope}
    <AvisoTope resumen={resumenTope} onEntendido={topeEntendido} />
  {:else if tipo === 'reimpresion' && mensajeReimpresion}
    <Aviso_ tipo={mensajeReimpresion.error ? 'error' : 'info'} testid="mensaje-reimpresion" titulo={mensajeReimpresion.texto} />
  {:else if tipo === 'informativo' && sinPermiso}
    <Aviso_ tipo="error" rol="alert" testid="aviso-sin-permiso" titulo={TEXTO_SIN_PERMISO}>
      {#snippet acciones()}
        <Boton tamano="chico" sinFoco onclick={() => onCambiarOperador?.()}>Cambiar operador</Boton>
        {@render cerrar(() => onCerrarSinPermiso?.())}
      {/snippet}
    </Aviso_>
  {:else if tipo === 'informativo' && avisoBueno}
    <Aviso_ tipo={avisoBueno.hecho ? 'listo' : 'info'} icono={avisoBueno.hecho ? 'listo' : 'reloj'} testid="aviso-caja-info" titulo={avisoBueno.titulo} texto={avisoBueno.texto}>
      {#snippet acciones()}{@render cerrar(onCerrarAvisoCaja)}{/snippet}
    </Aviso_>
  {:else if tipo === 'informativo' && avisoCaja}
    <Aviso_ tipo="atencion" rol="alert" testid="aviso-caja" titulo={avisoCaja}>
      {#snippet acciones()}{@render cerrar(onCerrarAvisoCaja, 'Esc')}{/snippet}
    </Aviso_>
  {:else if tipo === 'nota' && nota}
    <AvisoNota
      notas={nota.notas}
      error={nota.error}
      onHecha={(id) => onHechaNota?.(id)}
      onVerTodas={() => onVerNotas?.()}
      onCerrar={() => onCerrarNota?.()}
      onCerrarError={() => onCerrarErrorNota?.()}
    />
  {:else if tipo === 'retiro'}
    <Aviso_ tipo="info" icono="cajon" testid="aviso-retiro" titulo="Conviene hacer un retiro.">
      {#snippet acciones()}
        <Boton tamano="chico" sinFoco data-testid="aviso-retiro-hacer" disabled={modalAbierto} onclick={() => onHacerRetiro?.()}>Hacer un retiro</Boton>
        {@render cerrar(() => onCerrarRetiro?.())}
      {/snippet}
    </Aviso_>
  {/if}
{/snippet}

{#snippet lista(cuales: Candidato[])}
  {#each cuales as c (`${c.tipo}-${c.cobro?.id ?? c.cuenta?.esperaId ?? c.cuentaQR?.id ?? c.cuotas?.intentoId ?? 0}`)}
    {@render aviso(c)}
  {/each}
{/snippet}

{#snippet botonOcultos()}
  {#if ocultos > 0}
    <Boton sinFoco class="h-auto! min-h-9 {verTodos ? 'self-start' : 'self-stretch'}" data-testid="avisos-ocultos" aria-label={textoOcultos} title={textoOcultos} aria-expanded={verTodos} onclick={alTocarOcultos}>
      {verTodos ? 'Ver menos' : `Ver ${ocultos} ${ocultos === 1 ? 'aviso' : 'avisos'} más`}
    </Boton>
  {/if}
{/snippet}

{#snippet lineaSalud(a: NonNullable<typeof saludHay>, verLos: string | null = textoVerLos(avisosSalud.length))}
  {@const grave = a.nivel === 'grave'}
  <div
    class="flex items-center gap-2.5 rounded-control border px-2.5 py-2 text-control {grave ? 'border-error-borde bg-error-fondo' : 'border-atencion-borde bg-atencion-fondo'}"
    role="alert"
    data-testid="linea-aviso"
    data-nivel={a.nivel}
    data-codigo={a.codigo}
  >
    <Icono nombre="atencion" tamano={18} class={grave ? 'text-error' : 'text-atencion'} />
    <b class="min-w-0 flex-1" data-testid="linea-aviso-texto">{a.texto}</b>
    {#if verLos}<Boton tamano="chico" sinFoco data-testid="linea-aviso-ver" onclick={() => onVerAvisosSalud?.()}>{verLos}</Boton>{/if}
    <Boton variante="fantasma" tamano="chico" sinFoco soloIcono icono="cerrar" nombre="Cerrar aviso" data-testid="linea-aviso-cerrar" onclick={() => onCerrarSalud?.()} />
  </div>
{/snippet}

{#if saludPrincipal}
  <!-- Salud del sistema (T-PC4-04): con varios, el más grave y «Ver los N». Va en la banda solo sin otro aviso; los del
       tope y del retiro quedan detrás. -->
  <div class="mx-3 mb-2.5 flex shrink-0 gap-2" data-testid="aviso-salud">
    <div class="flex min-w-0 flex-1 flex-col gap-2">
      {@render lineaSalud(saludPrincipal)}
      {@render lista(visibles)}
    </div>
    {@render botonOcultos()}
  </div>
{:else if visibles.length > 0}
  <div
    class="flex gap-2 {flotante ? 'fixed inset-x-0 top-0 z-40 mx-auto max-h-[40vh] max-w-3xl overflow-y-auto px-4 pt-2' : 'mx-3 mb-2.5 max-h-44 shrink-0 overflow-y-auto'}"
    data-testid="banda-avisos"
  >
    <div class="flex min-w-0 flex-1 flex-col gap-2">
      {@render lista(visibles)}
      <!-- El aviso del sistema que quedó detrás de otro: se ve con «Ver N avisos más». -->
      {#if saludHay && reparto.saludALaVista}
        <!-- Desplegados van todos, uno por renglón: no hay un segundo «Ver». -->
        {@render lineaSalud(saludHay, otrosDeSalud.length > 0 ? 'Cómo está el sistema' : null)}
        {#each otrosDeSalud as a (a.codigo)}{@render lineaSalud(a, null)}{/each}
      {/if}
    </div>
    {@render botonOcultos()}
  </div>
{/if}
