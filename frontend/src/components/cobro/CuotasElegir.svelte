<script lang="ts">
  // Cuotas sin la tabla de recargos, igual en el ticket y en la deuda: 1, 3, 6 o «Otra», que abre el campo. Con el foco
  // en los botones, ← → cambian y un número escrito abre «Otra» con ese número (RN-15: se puede seguir sin mouse).
  import { tick } from 'svelte'
  import Campo from '../base/Campo.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'

  interface Props {
    id: string
    valor: string
    enviando: boolean
    /** Las cuotas nuevas, solo dígitos. */
    onCambiar: (cuotas: string, ev: Event) => void
  }
  const { id, valor, enviando, onCambiar }: Props = $props()

  const HABITUALES = ['1', '3', '6']
  const OPCIONES = [...HABITUALES.map((n) => ({ id: n, nombre: n })), { id: 'otra', nombre: 'Otra' }]
  let otraElegida = $state(false)
  const otra = $derived(otraElegida || !HABITUALES.includes(valor))

  const conValor = (value: string): Event => ({ currentTarget: { value }, target: null }) as unknown as Event

  async function abrirOtra(cuotas: string): Promise<void> {
    otraElegida = true
    onCambiar(cuotas, conValor(cuotas))
    await tick()
    document.getElementById(id)?.focus()
  }

  function elegir(opcion: string): void {
    if (opcion === 'otra') {
      void abrirOtra('')
      return
    }
    otraElegida = false
    onCambiar(opcion, conValor(opcion))
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.altKey || ev.ctrlKey || ev.metaKey || enviando) return
    if (/^\d$/.test(ev.key)) {
      ev.preventDefault()
      ev.stopPropagation()
      void abrirOtra(ev.key)
      return
    }
    if (ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight') return
    ev.preventDefault()
    ev.stopPropagation()
    const i = HABITUALES.indexOf(valor)
    const j = i + (ev.key === 'ArrowRight' ? 1 : -1)
    if (j >= 0 && j < HABITUALES.length) elegir(HABITUALES[j])
  }
</script>

<div class="flex items-end gap-2">
  <div>
    <div class="mb-0.75 text-minimo font-semibold text-tinta-suave" aria-hidden="true">Cuotas</div>
    <!-- Con «Otra» el foco va al campo; si no, a los botones. -->
    <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
    <div role="group" aria-label="Cuotas" tabindex={otra ? -1 : 0} data-campo={otra ? undefined : 'cuotas'} data-cuotas={valor} class="rounded-control" onkeydown={alTeclear}>
      <FilaBotones etiqueta="Cantidad de cuotas" opciones={OPCIONES} elegido={otra ? 'otra' : valor} onElegir={elegir} deshabilitado={enviando} sinFoco class="[&>button]:h-8.5 [&>button]:min-w-10.5" />
    </div>
  </div>
  {#if otra}
    <Campo
      {id}
      rotulo="Cuotas"
      rotuloOculto
      class="w-16"
      derecha
      data-campo="cuotas"
      inputmode="numeric"
      disabled={enviando}
      value={valor}
      oninput={(ev) => {
        const el = ev.currentTarget as HTMLInputElement
        el.value = el.value.replace(/\D/g, '')
        otraElegida = true
        onCambiar(el.value, ev)
      }}
    />
  {/if}
</div>
