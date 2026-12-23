<script lang="ts">
  // «Cómo está el sistema» (RF-75; lámina Z-Salud): los avisos de salud en dos grupos, cada uno con el botón que dice a
  // dónde lleva. Se abre encima del modal que la llama (caja o previa del Z). La ✕, «Cerrar» y Esc la cierran; Esc lo
  // resuelve quien la monta (teclado/caja.ts). Modo MODAL: el lector se ignora.
  import { onMount } from 'svelte'
  import { textoAviso } from '../../lib/agendaVista'
  import { hrefSeccionConfiguracion } from '../../lib/gestion'
  import type { Aviso } from '../../lib/saludApi'
  import { agruparAvisos } from '../../lib/saludVista'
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
  }
  const { avisos, onCerrar, ariaCerrar = 'Cerrar', enCierre = false }: Props = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  /** La prueba de restauración ya quedó registrada: ese aviso se saca. */
  let probado = $state(false)
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  // Los pagos a proveedores por vencer (RF-43) también van acá, solo para el Dueño.
  const todos = $derived<Aviso[]>([
    ...avisos.filter((a) => !(probado && a.codigo === 'RESTAURACION_SIN_PROBAR')),
    ...(esDueno
      ? pagosAvisos.avisos.map((a) => ({ codigo: `PAGO_${a.datos.pagoPendienteId}`, nivel: a.nivel, texto: textoAviso(a), datos: {} as Record<string, unknown> }))
      : []),
  ])
  const grupos = $derived(agruparAvisos(todos))

  function accion(codigo: string): { texto: string; href: string } | null {
    if (codigo === 'PENDIENTE_CAE') return { texto: 'Ir a Facturas', href: '#/facturacion-pendiente' }
    if (codigo.startsWith('PAGO_')) return { texto: 'Ver la agenda', href: '#/compras' }
    if (!esDueno) return null
    if (codigo.startsWith('BACKUP_')) return { texto: 'Ir a Copias', href: hrefSeccionConfiguracion('backup') }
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
        {@const a = enCierre ? null : accion(p.aviso.codigo)}
        <div
          role={g.grupo === 'resolver' ? 'alert' : 'status'}
          data-testid="linea-aviso"
          data-nivel={p.aviso.nivel}
          data-codigo={p.aviso.codigo}
          class="flex shrink-0 items-center gap-2.5 rounded-control border px-2.5 py-2 text-control {g.grupo === 'resolver' ? 'border-error-borde bg-error-fondo' : 'border-atencion-borde bg-atencion-fondo'}"
        >
          <Icono nombre="atencion" tamano={18} class={g.grupo === 'resolver' ? 'text-error' : 'text-atencion'} />
          <span class="min-w-0 flex-1">
            <b data-testid="linea-aviso-texto">{p.titulo}</b>
            {#if p.detalle}<span class="text-tinta-suave">{p.detalle}</span>{/if}
          </span>
          {#if a}
            <Boton tamano="chico" sinFoco onclick={() => ir(a.href)}>{a.texto}</Boton>
          {/if}
          {#if p.aviso.codigo === 'RESTAURACION_SIN_PROBAR' && esDueno && !enCierre}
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
