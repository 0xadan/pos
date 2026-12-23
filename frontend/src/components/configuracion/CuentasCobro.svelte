<script lang="ts">
  // Cuentas de cobro (RF-07), con PIN (RN-21). T-PC1-24; Mercado Pago T-PC2-02; cobros y facturación T-PC2-09.
  // T-DIS-06 (lienzo Configuracion, relevamiento 7.1–7.8): «+ Conectar cuenta» arriba a la derecha; una tarjeta por
  // cuenta con su nombre, el CUIT y qué hace, la insignia «✓ Conectada» o «Manual», «Probar» (solo con Mercado Pago:
  // verifica el token sin PIN, como «Verificar de nuevo») y «Editar» (modal CuentaEditar con todo lo de antes).
  // Las dadas de baja van al final, en gris, con «Reactivar» y también «Editar» (sus datos se pueden cambiar).
  import type { Snippet } from 'svelte'
  import { etiquetasCuenta, insigniaCuenta } from '../../lib/configuracionVista'
  import type { crearAdminCuentas, CuentaCobro } from '../../lib/cuentasApi'
  import { cuitConGuiones } from '../../lib/conciliacionVista'
  import { textosAvisos, type crearClienteMP } from '../../lib/cuentasMP'
  import { operador } from '../../stores/operador.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import MenuMas, { type ItemMenuMas } from '../gestion/MenuMas.svelte'
  import { CLASE_BOTON_SUAVE, confirmarQuitarMP, GUARDADO, mensajeDe, type ConfirmarAccion, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    admin,
    cuentas,
    recargar,
    pedirPin,
    mp,
    abrirCuenta,
    abrirComisiones,
    pie,
  }: {
    admin: ReturnType<typeof crearAdminCuentas>
    cuentas: CuentaCobro[]
    recargar: () => Promise<void>
    pedirPin: PedirPin
    mp: ReturnType<typeof crearClienteMP>
    /** Abre el alta (null) o la edición de una cuenta. */
    abrirCuenta: (id: number | null, origen: HTMLElement) => void
    /** Abre las comisiones de una cuenta activa (RN-26); el Cajero no las ve: la ruta es del Dueño. */
    abrirComisiones: (id: number, origen: HTMLElement) => void
    /** Lo que sigue a la última cuenta (lienzo 00f4: «Cobro con Mercado Pago»), dentro del mismo desplazamiento. */
    pie?: Snippet
  } = $props()

  let estado = $state('')
  let error = $state('')
  let probando = $state<number | null>(null)
  let pruebas = $state<Record<number, 'ok' | 'fallo'>>({})

  const esCajero = $derived(operador.estado.rol === 'CAJERO')
  const ordenadas = $derived([...cuentas.filter((c) => c.activo), ...cuentas.filter((c) => !c.activo)])

  async function conPin(accion: (pin: string) => Promise<unknown>, confirmar?: ConfirmarAccion): Promise<void> {
    estado = ''
    error = ''
    try {
      if (!(await pedirPin(accion, undefined, confirmar))) return
      await recargar()
      estado = GUARDADO
    } catch (e) {
      error = mensajeDe(e)
    }
  }

  // «⋯» de cada cuenta (lienzo 00f4): «Probar» (solo con Mercado Pago) y «Comisiones» en las activas (el Cajero no las ve);
  // en las dadas de baja, «Editar» y «Quitar Mercado Pago».
  function itemsMenu(c: CuentaCobro): ItemMenuMas[] {
    const origen = () => (document.querySelector(`[data-testid="cuenta-menu-${c.id}"]`) as HTMLElement | null) ?? (document.activeElement as HTMLElement)
    const items: ItemMenuMas[] = []
    if (c.activo) {
      if (c.tieneToken) items.push({ id: 'probar', texto: probando === c.id ? 'Probando…' : 'Probar', deshabilitado: probando !== null, testid: `cuenta-probar-${c.id}`, onElegir: () => void probar(c) })
      if (!esCajero) items.push({ id: 'comisiones', texto: 'Comisiones', testid: `cuenta-comisiones-${c.id}`, onElegir: () => abrirComisiones(c.id, origen()) })
    } else if (!esCajero) {
      items.push({ id: 'editar', texto: 'Editar', testid: `cuenta-editar-${c.id}`, onElegir: () => abrirCuenta(c.id, origen()) })
      if (c.tieneToken) items.push({ id: 'quitar', texto: 'Quitar Mercado Pago', testid: `cuenta-quitar-mp-${c.id}`, onElegir: () => void conPin((pin) => mp.quitar(c.id, pin), confirmarQuitarMP(c.nombre)) })
    }
    return items
  }

  async function probar(c: CuentaCobro): Promise<void> {
    if (probando !== null) return
    estado = ''
    error = ''
    probando = c.id
    try {
      const avisos = textosAvisos((await mp.verificar(c.id)).avisos)
      pruebas[c.id] = 'ok'
      estado = [`${c.nombre}: conexión verificada.`, ...avisos].join(' ')
    } catch (e) {
      pruebas[c.id] = 'fallo'
      error = `${c.nombre}: ${mensajeDe(e)}`
    } finally {
      probando = null
    }
  }
</script>

<SeccionConfig titulo="Cuentas de cobro" descripcion="Las cuentas de Mercado Pago donde entran las transferencias, el QR y el Point. Cada una factura con su titular.">
  {#snippet accion()}
    {#if !esCajero}
      <button type="button" class="boton-gestion-primario" onclick={(ev) => abrirCuenta(null, ev.currentTarget)}>+ Conectar cuenta</button>
    {/if}
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <ul class="m-0 flex shrink-0 list-none flex-col gap-[0.75em] p-0">
    {#each ordenadas as c (c.id)}
      {@const ins = insigniaCuenta(c, pruebas[c.id])}
      <li
        class="flex min-h-[5em] items-center gap-[1em] rounded-[0.75em] border border-borde px-[1.125em] py-[0.75em] leading-[normal] {c.activo ? 'bg-superficie' : 'bg-suave'}"
        data-testid="cuenta-cobro-{c.id}"
      >
        <div class="min-w-0 flex-1">
          <div class="truncate text-[1.125em] font-bold {c.activo ? '' : 'text-tinta-2'}">{c.nombre}</div>
          <!-- Lienzo 64be: el CUIT y una etiqueta por cada cosa que hace la cuenta. -->
          <div class="mt-[0.1875em] flex min-w-0 items-center gap-[0.375em] overflow-hidden text-[0.875em] text-tinta-2" data-testid="detalle-cuenta">
            <span class="mr-[0.25em] whitespace-nowrap tabular-nums">CUIT {cuitConGuiones(c.cuit)}</span>
            {#each etiquetasCuenta(c) as e (e)}
              <span class="inline-flex h-[1.76em] items-center rounded-[0.56em] bg-superficie-2 px-[0.64em] text-[0.89em] font-semibold whitespace-nowrap text-tinta-suave">{e}</span>
            {/each}
          </div>
        </div>
        <Insignia tono={ins.tono} texto={ins.texto} testid="insignia-cuenta" />
        {#if esCajero}
          <!-- Solo lectura: el Cajero no edita ni reactiva cuentas. -->
        {:else if c.activo}
          <button type="button" class={CLASE_BOTON_SUAVE} onclick={(ev) => abrirCuenta(c.id, ev.currentTarget)}>Editar</button>
        {:else}
          <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void conPin((pin) => admin.activarCuenta(c.id, true, pin))}>Reactivar</button>
        {/if}
        {#if itemsMenu(c).length > 0}
          <MenuMas soloIcono texto="Más acciones de {c.nombre}" testid="cuenta-menu-{c.id}" items={itemsMenu(c)} />
        {/if}
      </li>
    {/each}
  </ul>
  {#if pie}{@render pie()}{/if}
</SeccionConfig>
