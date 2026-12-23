<script lang="ts">
  // «Local y equipos» (lienzo 64be, ConfComercio): junta lo que antes eran Comercio, Impresora, Impresión y Balanza. Un solo
  // «Guardar» con un solo PIN (RN-21) que manda cada parte a su archivo. Sin jerga: «Tamaño de la letra» (columnas 42/48),
  // «Conexión 1 / 2» del cajón (pin 2/5) y «Elegir archivo» de la balanza. Los botones de prueba todavía no tienen backend
  // (PENDIENTE-BACKEND: docs/tareas/BACKEND-PENDIENTE.md): avisan «Todavía no está disponible.» en ámbar.
  import { untrack } from 'svelte'
  import { crearClienteConfiguracionPaneles, mensajePendiente } from '../../lib/configuracionPanelesApi'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { opcionesImpresionModo, CHIPS_IMPRESION_DEFAULT } from '../../lib/configuracionVista'
  import { aplicarDensidad, guardarDensidad, leerDensidad, OPCIONES_DENSIDAD, type Densidad } from '../../lib/densidad'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import { mensajeDe, type GuardarVarias, type PedirPin } from './comun'
  import BotonGuardar from './BotonGuardar.svelte'
  import { PENDIENTE } from '../../lib/pendientesGestion'
  import Candado from './Candado.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'
  import Segmentado from './Segmentado.svelte'

  let { config, guardarVarias, pedirPin }: { config: Configuracion; guardarVarias: GuardarVarias; pedirPin: PedirPin } = $props()

  const paneles = crearClienteConfiguracionPaneles()
  const dato = <T,>(v: unknown, por: T): T => (v === undefined || v === null ? por : (v as T))

  function inicial() {
    return {
      nombre_fantasia: dato(config.comercio.valores.nombre_fantasia, ''),
      direccion: dato(config.comercio.valores.direccion, ''),
      telefono: dato(config.comercio.valores.telefono, ''),
      columnas: String(dato(config.impresora.valores.columnas, 48)),
      cajon_pin: String(dato(config.impresora.valores.cajon_pin, 2)),
      modo: String(dato(config.flags.valores.impresion_modo, 'nunca')),
      porDefecto: String(dato(config.flags.valores.impresion_default, 'no_imprimir')),
      archivo: String(dato(config.balanza?.valores.archivo_plu, '')),
    }
  }
  let b = $state(untrack(inicial))
  let base = $state(untrack(inicial))
  const opcionesModo = opcionesImpresionModo(untrack(() => String(config.flags.valores.impresion_modo)))
  const cambio = $derived(JSON.stringify(b) !== JSON.stringify(base))
  const hayBalanza = $derived(config.balanza !== undefined)
  const formato = $derived(String(config.balanza?.valores.formato_plu ?? ''))
  const tipoBalanza = $derived(formato === 'generico-1' ? 'Genérica' : formato)
  const nombreArchivo = $derived(b.archivo.trim() === '' ? 'La carpeta de siempre' : (b.archivo.trim().split('/').pop() ?? b.archivo))
  let verArchivo = $state(false)
  // Tamaño de la interfaz: es de este equipo (localStorage), se aplica al tocarlo y no pasa por «Guardar» ni pide PIN.
  let densidad = $state<Densidad>(leerDensidad())
  function elegirDensidad(d: Densidad): void {
    densidad = d
    guardarDensidad(d)
    aplicarDensidad(d)
  }
  let estado = $state('')
  let error = $state('')
  let pendiente = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    pendiente = ''
    const partes = [
      { nombre: 'comercio' as const, cambios: { nombre_fantasia: b.nombre_fantasia, direccion: b.direccion, telefono: b.telefono } },
      { nombre: 'impresora' as const, cambios: { columnas: Number(b.columnas), cajon_pin: Number(b.cajon_pin) } },
      { nombre: 'flags' as const, cambios: { impresion_modo: b.modo, impresion_default: b.porDefecto } },
      ...(hayBalanza ? [{ nombre: 'balanza' as const, cambios: { archivo_plu: b.archivo.trim() } }] : []),
    ]
    try {
      estado = await guardarVarias(partes)
      if (estado !== '') base = { ...b }
    } catch (e) {
      error = mensajeDe(e)
    }
  }

  async function prueba(accion: () => Promise<unknown>): Promise<void> {
    estado = ''
    error = ''
    pendiente = ''
    try {
      await accion()
    } catch (e) {
      pendiente = mensajePendiente(e)
    }
  }

  const BOTON = 'boton-fila'
  const TARJETA = 'flex shrink-0 flex-col overflow-hidden rounded-[0.75em] border border-borde bg-superficie leading-[normal]'
  const CABECERA = 'flex min-h-[2.75em] items-center gap-[0.75em] border-b border-superficie-2 bg-fondo py-[0.25em] pr-[0.625em] pl-[1.125em]'
  const TITULO = 'm-0 flex-1 text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase'
  const FILA = 'flex min-h-[3.875em] items-center gap-[1em] px-[1.125em] py-[0.5em]'
</script>

<SeccionConfig titulo="Local y equipos" descripcion="Lo del ticket, la impresora, el cajón y la balanza. Se guarda todo junto con el PIN del Dueño.">
  {#snippet accion()}
    <BotonGuardar inactivo={!cambio} onclick={() => void alGuardar()} testid="local-guardar" />
  {/snippet}
  {#snippet avisos()}
    <Resultado {estado} {error} />
    {#if pendiente}<AvisoGestion tono="aviso" texto={pendiente} testid="local-pendiente" onCerrar={() => (pendiente = '')} />{/if}
  {/snippet}

  <div class={TARJETA}>
    <div class={CABECERA}><h3 class={TITULO}>El local</h3></div>
    <div class="grid grid-cols-[1.3fr_1.3fr_0.8fr] gap-[0.75em] px-[1.125em] pt-[0.75em] pb-[0.875em]">
      <div class="min-w-0">
        <label class="etiqueta-campo" for="comercio-nombre">Nombre del local</label>
        <input id="comercio-nombre" class="campo-gestion" bind:value={b.nombre_fantasia} />
      </div>
      <div class="min-w-0">
        <label class="etiqueta-campo" for="comercio-direccion">Dirección</label>
        <input id="comercio-direccion" class="campo-gestion" bind:value={b.direccion} />
      </div>
      <div class="min-w-0">
        <label class="etiqueta-campo" for="comercio-telefono">Teléfono</label>
        <input id="comercio-telefono" class="campo-gestion" inputmode="tel" bind:value={b.telefono} />
      </div>
    </div>
  </div>

  <div class={TARJETA}>
    <div class={CABECERA}>
      <h3 class={TITULO}>Impresora de tickets</h3>
      {#if PENDIENTE.equiposPruebas}<button type="button" class={BOTON} data-testid="imprimir-prueba" onclick={() => void prueba(() => paneles.imprimirPrueba())}>Imprimir prueba</button>{/if}
    </div>
    <div class="{FILA} border-b border-superficie-2">
      <span class="min-w-0 flex-1"><b class="block font-semibold">Ticket al cobrar</b></span>
      <Segmentado opciones={opcionesModo} elegido={b.modo} onElegir={(id) => (b.modo = id)} etiqueta="Ticket al cobrar" testid="chips-impresion-modo" />
    </div>
    {#if b.modo === 'preguntar'}
      <div class="{FILA} border-b border-superficie-2">
        <span class="min-w-0 flex-1"><b class="block font-semibold">Si pregunta, Enter hace</b></span>
        <Segmentado opciones={CHIPS_IMPRESION_DEFAULT} elegido={b.porDefecto as 'imprimir' | 'no_imprimir'} onElegir={(id) => (b.porDefecto = id)} etiqueta="Si pregunta, Enter hace" testid="chips-impresion-default" />
      </div>
    {/if}
    <div class="{FILA} border-b border-superficie-2">
      <span class="min-w-0 flex-1"><b class="block font-semibold">Tamaño de la letra</b></span>
      <Segmentado
        opciones={[
          { id: '42', texto: 'Grande' },
          { id: '48', texto: 'Chica' },
        ]}
        elegido={b.columnas}
        onElegir={(id) => (b.columnas = id)}
        etiqueta="Tamaño de la letra"
        testid="chips-columnas"
      />
    </div>
    <div class={FILA}>
      <span class="min-w-0 flex-1">
        <b class="block font-semibold">Cajón de la plata</b>
        <span class="mt-[0.125em] block text-[0.875em] text-tinta-2">Si no abre, probá con la otra conexión.</span>
      </span>
      <span class="flex items-center gap-[0.625em]">
        <Segmentado
          opciones={[
            { id: '2', texto: 'Conexión 1' },
            { id: '5', texto: 'Conexión 2' },
          ]}
          elegido={b.cajon_pin}
          onElegir={(id) => (b.cajon_pin = id)}
          etiqueta="Conexión del cajón"
          testid="chips-pin-cajon"
        />
        {#if PENDIENTE.equiposPruebas}<button
          type="button"
          class="{BOTON} gap-[0.375em]"
          data-testid="abrir-cajon"
          onclick={() => void prueba(() => pedirPin((pin) => paneles.abrirCajon(pin), { para: 'Para abrir', que: 'el cajón' }))}><Candado />Abrir cajón</button
        >{/if}
      </span>
    </div>
  </div>

  {#if hayBalanza}
    <div class={TARJETA}>
      <div class={CABECERA}>
        <h3 class={TITULO}>Balanza</h3>
        {#if PENDIENTE.equiposPruebas}<button type="button" class={BOTON} data-testid="probar-balanza" onclick={() => void prueba(() => paneles.probarBalanza())}>Probar balanza</button>{/if}
      </div>
      <div class="{FILA} border-b border-superficie-2">
        <span class="min-w-0 flex-1">
          <b class="block font-semibold">Lista de productos de la balanza</b>
          <span class="mt-[0.125em] block text-[0.875em] text-tinta-2"><b class="font-semibold text-tinta" data-testid="balanza-archivo-nombre">{nombreArchivo}</b></span>
        </span>
        <button type="button" class={BOTON} aria-expanded={verArchivo} data-testid="elegir-archivo" onclick={() => (verArchivo = !verArchivo)}>Elegir archivo</button>
      </div>
      {#if verArchivo}
        <div class="border-b border-superficie-2 px-[1.125em] py-[0.75em]">
          <label class="etiqueta-campo" for="balanza-archivo">Dónde está el archivo en la computadora</label>
          <input id="balanza-archivo" class="campo-gestion" data-testid="balanza-archivo-plu" placeholder="/var/lib/pos/balanza/plu.csv" bind:value={b.archivo} />
        </div>
      {/if}
      <div class={FILA}>
        <span class="min-w-0 flex-1">
          <b class="block font-semibold">Tipo de balanza</b>
          <span class="mt-[0.125em] block text-[0.875em] text-tinta-2" data-testid="balanza-formato-plu">{tipoBalanza}</span>
        </span>
        {#if PENDIENTE.equiposPruebas}<button type="button" class={BOTON} data-testid="cambiar-tipo-balanza" onclick={() => void prueba(() => paneles.cambiarTipoBalanza())}>Cambiar</button>{/if}
      </div>
    </div>
  {/if}
  <div class={TARJETA} data-testid="tarjeta-densidad">
    <div class={CABECERA}><h3 class={TITULO}>Esta pantalla</h3></div>
    <div class={FILA}>
      <span class="min-w-0 flex-1">
        <b class="block font-semibold">Tamaño de las cosas</b>
        <span class="mt-[0.125em] block text-[0.875em] text-tinta-2">Vale solo para este equipo y cambia al tocarlo. Compacto muestra más en Gestión; la caja sigue cómoda para tocar.</span>
      </span>
      <Segmentado opciones={OPCIONES_DENSIDAD} elegido={densidad} onElegir={elegirDensidad} etiqueta="Tamaño de las cosas" testid="chips-densidad" />
    </div>
  </div>
</SeccionConfig>
