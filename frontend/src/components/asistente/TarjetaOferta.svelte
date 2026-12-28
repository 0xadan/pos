<script lang="ts">
  // Borrador «oferta» (RF-83, H-Asistente): queda apagada en Ofertas; activarla se hace en su ficha, con PIN.
  import { onMount } from 'svelte'
  import type { Borrador as BorradorApi } from '../../lib/asistenteApi'
  import { crearClienteOfertasApi, type ClienteOfertasApi, type Oferta } from '../../lib/ofertasApi'
  import { estadoVisible } from '../../lib/ofertasVista'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import Borrador from './Borrador.svelte'

  interface Props {
    borrador: Extract<BorradorApi, { tipo: 'OFERTA' }>
    onRevisarOferta: (ofertaId: number) => void
    /** Para pruebas. */
    ofertas?: Pick<ClienteOfertasApi, 'obtener'>
  }
  let { borrador, onRevisarOferta, ofertas = crearClienteOfertasApi(api) }: Props = $props()

  let oferta = $state<Oferta | null>(null)

  onMount(() => {
    let vivo = true
    ofertas
      .obtener(borrador.ofertaId)
      .then((o) => {
        if (vivo) oferta = o
      })
      .catch(() => {})
    return () => (vivo = false)
  })

  const titulo = $derived.by(() => {
    const n = oferta?.items?.length ?? 0
    return n > 0 ? `Oferta · ${n} ${n === 1 ? 'producto' : 'productos'}` : 'Oferta'
  })
  const estado = $derived(oferta ? estadoVisible(oferta, new Date()) : 'Borrador')
</script>

<Borrador
  tipo="OFERTA"
  {titulo}
  detalle={estado === 'Borrador' ? 'Queda apagada en Ofertas: el precio y las fechas los ponés vos.' : `Estado en Ofertas: ${estado}.`}
>
  {#snippet boton()}
    <Boton tamano="encabezado" data-testid="asistente-oferta-revisar" onclick={() => onRevisarOferta(borrador.ofertaId)}>Abrir la oferta</Boton>
  {/snippet}
</Borrador>
