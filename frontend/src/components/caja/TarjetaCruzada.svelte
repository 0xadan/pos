<script lang="ts">
  // Oferta sugerida (RF-84; C-Venta): aviso informativo sobre las acciones del ticket. El texto lo arma
  // el backend. No suena y ningún control toma el foco (RN-15): el lector sigue yendo al ticket.
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'

  let {
    texto,
    faltaUna = false,
    agregable = true,
    bloqueada = false,
    onAgregar,
    onCerrar,
  }: {
    texto: string
    /** Oferta por cantidad a la que le falta una (propuesta 0145). */
    faltaUna?: boolean
    /** false en «Le faltan…» del descuento por monto: no hay nada que agregar (RF-84). */
    agregable?: boolean
    /** Mientras se agrega, no admite otro toque (AD-2). */
    bloqueada?: boolean
    onAgregar: () => void
    onCerrar: () => void
  } = $props()
</script>

<div class="flex flex-none items-center gap-2.5 rounded-control border border-info-borde bg-azul-muy-claro px-2.5 py-2 text-control" role="status" aria-label="Oferta" data-testid="tarjeta-cruzada">
  <Icono nombre="info" tamano={18} class="text-azul" />
  <span class="min-w-0 flex-1">
    <b class="tabular-nums" data-testid="cruzada-texto">{texto}</b>
  </span>
  {#if agregable}
    <Boton tamano="chico" sinFoco data-testid="cruzada-agregar" disabled={bloqueada} onclick={onAgregar}>{faltaUna ? 'Agregar 1 más' : 'Agregar'}</Boton>
  {/if}
  <Boton variante="fantasma" tamano="chico" sinFoco soloIcono icono="cerrar" nombre="No, gracias" data-testid="cruzada-cerrar" onclick={onCerrar} />
</div>
