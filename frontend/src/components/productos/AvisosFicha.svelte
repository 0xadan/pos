<script lang="ts">
  // Avisos de la ficha, bajo la cabecera: error, éxito y el de la tarjeta «Foto» (RF-56), cada uno con su ✕.
  import { partirAviso, type AvisoFoto } from '../../lib/fotoProducto'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'

  interface Props {
    error: string | null
    ok: string | null
    avisoFoto: AvisoFoto | null
  }
  let { error = $bindable(), ok = $bindable(), avisoFoto = $bindable() }: Props = $props()
</script>

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}
{#if ok}
  <AvisoGestion tono="exito" texto={ok} onCerrar={() => (ok = null)} />
{/if}
{#if avisoFoto}
  {@const partes = partirAviso(avisoFoto.texto)}
  <AvisoGestion tono={avisoFoto.tono} texto={partes.fuerte} resto={partes.resto} testid="foto-aviso" onCerrar={() => (avisoFoto = null)} />
{/if}
