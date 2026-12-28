<script lang="ts">
  // Algo no se pudo leer: se dice y se ofrece «Reintentar» adentro del mismo aviso. Va en lugar de la lista, la tabla o las
  // tarjetas (nunca con ellas vacías debajo: un «$0» o un «No hay…» sería un dato que no se sabe).
  import Boton from './Boton.svelte'
  import Aviso from './Aviso.svelte'

  interface Props {
    /** «No se pudieron leer los clientes.» */
    mensaje: string
    /** El resto de la frase («Se muestra lo último que se supo.»). */
    texto?: string
    onReintentar: () => void
    ocupado?: boolean
    /** En la caja el cursor sigue en Código (RN-15). */
    sinFoco?: boolean
    testid?: string
    class?: string
  }
  const { mensaje, texto, onReintentar, ocupado = false, sinFoco = false, testid = 'error-carga', class: clase = 'shrink-0' }: Props = $props()
</script>

<Aviso tipo="error" rol="alert" titulo={mensaje} {texto} {testid} class={clase}>
  {#snippet acciones()}
    <Boton tamano="chico" {sinFoco} disabled={ocupado} data-testid="{testid}-reintentar" onclick={onReintentar}>{ocupado ? 'Reintentando…' : 'Reintentar'}</Boton>
  {/snippet}
</Aviso>
