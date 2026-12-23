<script lang="ts">
  // Avisos de la ficha, arriba de las columnas: error, éxito y el de la foto (RF-56), cada uno con su ✕.
  import Aviso from '../base/Aviso.svelte'
  import { partirAviso, type AvisoFoto } from '../../lib/fotoProducto'

  interface Props {
    error: string | null
    ok: string | null
    avisoFoto: AvisoFoto | null
  }
  let { error = $bindable(), ok = $bindable(), avisoFoto = $bindable() }: Props = $props()
</script>

{#if error}
  <Aviso tipo="error" titulo={error} rol="alert" onCerrar={() => (error = null)} />
{/if}
{#if ok}
  <Aviso tipo="listo" titulo={ok} onCerrar={() => (ok = null)} />
{/if}
{#if avisoFoto}
  {@const partes = partirAviso(avisoFoto.texto)}
  <Aviso tipo={avisoFoto.tono} titulo={partes.fuerte} texto={partes.resto} testid="foto-aviso" rol={avisoFoto.tono === 'error' ? 'alert' : 'status'} onCerrar={() => (avisoFoto = null)} />
{/if}
