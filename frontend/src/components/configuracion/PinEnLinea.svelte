<script lang="ts">
  // PIN del Dueño dentro de una ventana (láminas H-Conectar-Mercado-Pago, H-Conectar-Drive y H-Recuperar-copia): un solo
  // campo, sin ventana aparte. Lo manda la ventana que lo contiene en su propio pedido (RN-21); acá solo se junta.
  // Una ráfaga del lector no queda escrita (RN-15).
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { pinDesdeTexto } from '../../lib/ventanaPin'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'

  let {
    value = $bindable(''),
    elemento = $bindable(),
    texto = 'Pide el PIN del Dueño y queda registrado.',
    deshabilitado = false,
  }: {
    value?: string
    elemento?: HTMLInputElement
    texto?: string
    deshabilitado?: boolean
  } = $props()

  const guarda = crearGuardaRafaga<{ pin: string }>({
    capturar: () => ({ pin: value }),
    aplicar: (p) => (value = p.pin),
    esDeRafaga,
  })

  function alEditar(ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    if (guarda.restaurarSi(ev, (p) => campo.value === p.pin)) return
    value = pinDesdeTexto(campo.value)
    if (campo.value !== value) campo.value = value
  }
</script>

<div class="flex items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
  <Icono nombre="candado" tamano={17} class="text-tinta-suave" />
  <span class="min-w-0 flex-1 text-detalle text-tinta-suave">{texto}</span>
  <CampoPin bind:elemento {value} oninput={alEditar} onkeydown={(ev) => guarda.alTeclear(ev)} disabled={deshabilitado} />
</div>
