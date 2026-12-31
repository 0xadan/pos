<script lang="ts">
  // Un campo de modelo de la IA (H-Modelo-IA; T-NUE-156): siempre se puede escribir; la flecha (o Alt + ↓) abre la
  // lista de Google, que se achica con lo escrito. El foco no sale del campo (combobox).
  import { tick } from 'svelte'
  import type { ModeloDisponible } from '../../lib/iaApi'
  import { filtrarModelos, type FallaLista } from '../../lib/modelosIA'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Icono from '../base/Icono.svelte'
  import Menu from '../base/Menu.svelte'
  import type { ItemMenu } from '../base/menu'

  interface Props {
    rotulo: string
    value: string
    /** El que está en uso: lleva «En uso» en la lista. */
    vigente: string
    /** null = todavía no llegó. */
    opciones: readonly ModeloDisponible[] | null
    cargando: boolean
    falla: FallaLista | null
    /** Se abrió la lista: recién acá se pide. */
    onAbrir: () => void
    invalido?: boolean
    disabled?: boolean
    alinear?: 'izquierda' | 'derecha'
    testid: string
  }
  let { rotulo, value = $bindable(), vigente, opciones, cargando, falla, onAbrir, invalido = false, disabled = false, alinear = 'izquierda', testid }: Props = $props()

  const propio = $props.id()
  const idLista = `${propio}-lista`
  let abierto = $state(false)
  let activo = $state(-1)
  /** Lo escrito desde que se abrió: al abrir se ven todos, aunque el campo ya tenga un nombre. */
  let escrito = $state('')
  let campo = $state<HTMLInputElement>()

  const items = $derived<ItemMenu[]>(
    filtrarModelos(opciones ?? [], escrito).map((m) => ({
      id: m.id,
      texto: m.nombre,
      nota: m.id,
      marca: m.id === vigente ? 'En uso' : undefined,
      onElegir: () => elegir(m.id),
    })),
  )

  function abrir(): void {
    escrito = ''
    activo = -1
    abierto = true
    onAbrir()
  }

  function elegir(id: string): void {
    value = id
    abierto = false
    campo?.focus()
  }

  function alternar(): void {
    campo?.focus()
    if (abierto) abierto = false
    else abrir()
  }

  function alEscribir(ev: Event): void {
    value = (ev.currentTarget as HTMLInputElement).value
    // Sin ser de una tecla es la vuelta atrás de una lectura del lector (RN-15): la lista no queda abierta.
    if (!ev.isTrusted) abierto = false
    escrito = value
    activo = -1
  }

  async function alTeclear(ev: KeyboardEvent): Promise<void> {
    if (ev.altKey && ev.key === 'ArrowDown') {
      ev.preventDefault()
      if (!abierto) abrir()
      return
    }
    if (!abierto) return
    if (ev.key === 'Enter') {
      ev.preventDefault()
      const it = items[activo]
      if (it) it.onElegir?.()
      else abierto = false
      return
    }
    if (ev.key !== 'ArrowDown' && ev.key !== 'ArrowUp') return
    ev.preventDefault()
    const n = items.length
    if (n === 0) return
    activo = ev.key === 'ArrowDown' ? (activo + 1) % n : (activo <= 0 ? n : activo) - 1
    await tick()
    document.getElementById(`${idLista}-${activo}`)?.scrollIntoView({ block: 'nearest' })
  }
</script>

<Menu texto="Modelos de {rotulo.replace('Modelo de ', '')}" {items} {idLista} {alinear} {testid} bind:abierto bind:activo class="flex-1">
  {#snippet disparador()}
    <Campo
      {rotulo}
      {invalido}
      {disabled}
      bind:elemento={campo}
      {value}
      data-testid={testid}
      role="combobox"
      aria-expanded={abierto}
      aria-controls={abierto ? idLista : undefined}
      aria-activedescendant={abierto && activo >= 0 ? `${idLista}-${activo}` : undefined}
      aria-autocomplete="list"
      autocapitalize="off"
      oninput={alEscribir}
      onkeydown={(ev) => void alTeclear(ev)}
    >
      {#snippet final()}
        <button
          type="button"
          class="flex h-full w-8.5 shrink-0 cursor-pointer items-center justify-center border-0 border-l border-linea disabled:cursor-default {abierto
            ? 'bg-azul-claro text-azul'
            : 'bg-transparent text-tinta-suave'}"
          aria-label="Ver la lista de modelos de {rotulo.replace('Modelo de ', '')}"
          aria-expanded={abierto}
          {disabled}
          onmousedown={(ev) => ev.preventDefault()}
          onclick={alternar}><Icono nombre="abajo" tamano={15} /></button
        >
      {/snippet}
    </Campo>
  {/snippet}

  {#if cargando}
    <div role="status" class="flex h-8.5 items-center gap-2.5 px-3 text-control text-tinta-suave">
      <span aria-hidden="true" class="size-3.5 shrink-0 animate-spin rounded-full border-2 border-azul border-r-transparent motion-reduce:animate-none"></span>Buscando los modelos…
    </div>
  {:else if falla}
    <div role="status" class="flex min-h-8.5 items-center gap-2 py-1 pr-2 pl-3 text-control text-tinta-suave">
      <Icono nombre={falla.icono} />
      <span class="min-w-0 flex-1">{falla.texto}</span>
      {#if falla.reintentar}<Boton tamano="renglon" sinFoco onclick={onAbrir}>Reintentar</Boton>{/if}
    </div>
  {:else}
    <div role="status" class="flex h-8.5 items-center px-3 text-control text-tinta-suave">Ninguno de la lista se llama así.</div>
  {/if}
</Menu>
