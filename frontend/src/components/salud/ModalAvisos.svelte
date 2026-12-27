<script lang="ts">
  // «Cómo está el sistema» (RF-75; lámina Z-Salud): los avisos de salud en dos grupos, cada uno con el botón que dice a
  // dónde lleva. Se abre encima del modal que la llama (caja o previa del Z). La ✕, «Cerrar» y Esc la cierran; Esc lo
  // resuelve quien la monta (teclado/caja.ts). Modo MODAL: el lector se ignora.
  import { onMount } from 'svelte'
  import { textoAviso } from '../../lib/agendaVista'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { crearClienteBackups } from '../../lib/backupsApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefSeccionConfiguracion } from '../../lib/gestion'
  import { accionDeAviso, cuitSinAfuera, esPuestaEnMarcha } from '../../lib/hoyVista'
  import type { Aviso } from '../../lib/saludApi'
  import { agruparAvisos, type AvisoPartido } from '../../lib/saludVista'
  import { operador } from '../../stores/operador.svelte'
  import { pagosAvisos } from '../../stores/pagosAvisos.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { ventanaPin } from '../../stores/ventanaPin.svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    avisos: readonly Aviso[]
    onCerrar: () => void
    /** Nombre accesible de la ✕: «Cerrar» en la caja, «Volver al cierre» en la previa del Z. */
    ariaCerrar?: string
    /** Encima del cierre: sin botones que saquen de la pantalla y lo dejen a medias. */
    enCierre?: boolean
    /** Abierto desde «Hoy»: lo de la puesta en marcha lleva sus botones (propuesta 0160). */
    onNadaAfuera?: (cuit: string) => void
  }
  const { avisos, onCerrar, ariaCerrar = 'Cerrar', enCierre = false, onNadaAfuera }: Props = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  /** La prueba de restauración ya quedó registrada: ese aviso se saca. */
  let probado = $state(false)
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  const desdeHoy = $derived(onNadaAfuera !== undefined)
  // Los pagos a proveedores por vencer (RF-43) también van acá, solo para el Dueño.
  const todos = $derived<Aviso[]>([
    ...avisos.filter((a) => !(probado && a.codigo === 'RESTAURACION_SIN_PROBAR')),
    ...(esDueno
      ? pagosAvisos.avisos.map((a) => ({ codigo: `PAGO_${a.datos.pagoPendienteId}`, nivel: a.nivel, texto: textoAviso(a), datos: {} as Record<string, unknown> }))
      : []),
  ])
  const grupos = $derived(agruparAvisos(todos))

  /** Días desde la última subida a Drive que salió bien; null si no se sabe. */
  let diasSinSubir = $state<number | null>(null)
  /** Cómo salió «Probar» la impresora. */
  let prueba = $state<string | null>(null)

  function ticketRechazado(v: unknown): string {
    const f = (typeof v === 'object' && v !== null ? v : {}) as { numero_ticket?: unknown; monto_centavos?: unknown }
    const venta = typeof f.numero_ticket === 'number' && f.numero_ticket > 0 ? `Venta ${f.numero_ticket.toLocaleString('es-AR')} · ` : ''
    return Number.isSafeInteger(f.monto_centavos) ? `${venta}${formatearPantalla(f.monto_centavos as number)}` : ''
  }

  /** Título y renglón de cada aviso como la lámina Z-Salud; los que no dibuja quedan como vienen. */
  function renglon(p: AvisoPartido): { titulo: string; detalle: string } {
    const { codigo, datos, texto } = p.aviso
    if (codigo === 'FACTURA_RECHAZADA') {
      const n = typeof datos.cantidad === 'number' ? datos.cantidad : 1
      const primera = Array.isArray(datos.facturas) ? ticketRechazado(datos.facturas[0]) : ''
      return { titulo: n === 1 ? '1 factura rechazada por ARCA.' : `${n} facturas rechazadas por ARCA.`, detalle: primera ? `${primera}.` : '' }
    }
    if (codigo === 'IMPRESORA_SIN_RESPUESTA') return { titulo: texto, detalle: prueba ?? 'Revisá el cable y que esté prendida.' }
    if (codigo === 'TOPE_ANUAL_ALTO') return { titulo: texto, detalle: 'Conviene cobrar con otra cuenta.' }
    if (codigo === 'BACKUP_NO_SUBIDO') {
      const n = diasSinSubir
      return { titulo: n !== null && n >= 2 ? `Hace ${n} días que no se sube la copia a Google Drive.` : texto, detalle: '' }
    }
    if (codigo === 'CERTIFICADO_POR_VENCER') return { titulo: texto, detalle: '' }
    if (codigo === 'DISCO_CASI_LLENO') {
      const libre = /\(([^)]*?)\s+libre\)/.exec(texto)?.[1]
      return { titulo: libre ? `El disco está casi lleno: queda el ${libre}.` : 'El disco está casi lleno.', detalle: 'Avisá a quien te instaló el sistema.' }
    }
    return p
  }

  async function probarImpresora(): Promise<void> {
    prueba = null
    try {
      await api.pedir<unknown>('POST', '/api/diagnostico/imprimir')
      prueba = 'Se mandó la página de prueba.'
    } catch (e) {
      prueba = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    }
  }

  function accion(codigo: string): { texto: string; href: string } | null {
    if (codigo === 'FACTURA_RECHAZADA') return { texto: 'Ir a Facturas', href: '#/facturacion-pendiente' }
    if (codigo === 'PENDIENTE_CAE') return { texto: 'Ir a Facturas', href: '#/facturacion-pendiente' }
    if (codigo.startsWith('PAGO_')) return { texto: 'Ver la agenda', href: '#/compras' }
    if (!esDueno) return null
    // «Hoy» no tiene la ventanita del PIN de «Ya lo probé»: se anota en Copias, donde está el mismo botón.
    if (codigo.startsWith('BACKUP_') || (desdeHoy && codigo === 'RESTAURACION_SIN_PROBAR')) return { texto: 'Ir a Copias', href: hrefSeccionConfiguracion('backup') }
    if (codigo === 'TOPE_ANUAL_ALTO') return { texto: 'Ver el tope', href: hrefSeccionConfiguracion('facturacion') }
    if (codigo.startsWith('CERTIFICADO_')) return { texto: 'Ver el certificado', href: hrefSeccionConfiguracion('facturacion') }
    return null
  }

  function ir(href: string): void {
    onCerrar()
    window.location.hash = href
  }

  function yaLoProbe(): void {
    ventanaPin.pedir({
      para: 'Para',
      que: 'registrar la prueba de la copia',
      linea: 'Ya probé restaurar la copia',
      enviar: async (pin) => {
        await api.pedir<unknown>('POST', '/api/backups/prueba-restauracion', { pin })
        probado = true
        return { listo: true }
      },
    })
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    if (esDueno && avisos.some((a) => a.codigo === 'BACKUP_NO_SUBIDO')) {
      void crearClienteBackups(api)
        .listar()
        .then((l) => {
          const subidas = l.map((b) => (b.subida?.subidoEn ? Date.parse(b.subida.subidoEn) : NaN)).filter(Number.isFinite)
          if (subidas.length > 0) diasSinSubir = Math.floor((Date.now() - Math.max(...subidas)) / 86_400_000)
        })
        .catch(() => {
          // Sin el dato queda la frase del aviso.
        })
    }
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })
</script>

<Ventana
  titulo="Cómo está el sistema"
  idTitulo="titulo-avisos"
  tamano="max-w-160"
  capa="encima"
  testid="modal-avisos"
  testidCerrar="modal-avisos-cerrar"
  {ariaCerrar}
  bind:dialogo
  {onCerrar}
>
  <div class="flex flex-col gap-3" data-testid="avisos-lista">
    {#if grupos.length === 0}
      <p class="m-0 py-4 text-center text-panel text-tinta-suave">Todo en orden.</p>
    {/if}
    {#each grupos as g (g.grupo)}
      <h3 class="m-0 flex h-7.5 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul" data-testid="avisos-grupo-{g.grupo}">{g.titulo}</h3>
      {#each g.avisos as p (p.aviso.codigo + p.titulo)}
        {@const deHoy = onNadaAfuera !== undefined && esPuestaEnMarcha(p.aviso) ? accionDeAviso(p.aviso.codigo, p.aviso.datos) : null}
        {@const cuit = onNadaAfuera === undefined ? null : cuitSinAfuera(p.aviso)}
        {@const a = enCierre ? null : (accion(p.aviso.codigo) ?? (deHoy && { texto: deHoy.rotulo, href: deHoy.href }))}
        {@const r = renglon(p)}
        <div
          role={g.grupo === 'resolver' ? 'alert' : 'status'}
          data-testid="linea-aviso"
          data-nivel={p.aviso.nivel}
          data-codigo={p.aviso.codigo}
          class="flex shrink-0 items-center gap-2.5 rounded-control border px-2.5 py-2 text-control {g.grupo === 'resolver' ? 'border-error-borde bg-error-fondo' : 'border-atencion-borde bg-atencion-fondo'}"
        >
          <Icono nombre="atencion" tamano={18} class={g.grupo === 'resolver' ? 'text-error' : 'text-atencion'} />
          <span class="min-w-0 flex-1">
            <b data-testid="linea-aviso-texto">{r.titulo}</b>
            {#if r.detalle}<span class="text-tinta-suave">{r.detalle}</span>{/if}
          </span>
          {#if a}
            <Boton tamano="chico" sinFoco onclick={() => ir(a.href)}>{a.texto}</Boton>
          {/if}
          {#if cuit}
            <Boton tamano="chico" sinFoco data-testid="aviso-nada-afuera" onclick={() => onNadaAfuera?.(cuit)}>No facturé nada afuera</Boton>
          {/if}
          {#if p.aviso.codigo === 'IMPRESORA_SIN_RESPUESTA' && esDueno && !enCierre}
            <Boton tamano="chico" sinFoco data-testid="aviso-probar-impresora" onclick={() => void probarImpresora()}>Probar</Boton>
          {/if}
          {#if p.aviso.codigo === 'RESTAURACION_SIN_PROBAR' && esDueno && !enCierre && !desdeHoy}
            <Boton tamano="chico" sinFoco data-testid="aviso-ya-lo-probe" onclick={yaLoProbe}>Ya lo probé</Boton>
          {/if}
        </div>
      {/each}
    {/each}
  </div>
  {#snippet pie()}
    <Boton variante="principal" sinFoco onclick={onCerrar}>Cerrar</Boton>
  {/snippet}
</Ventana>
