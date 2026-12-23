<script lang="ts">
  // Asistente e IA (H-Asistente-e-IA; RF-82, RN-21, ADR 0079): prender las funciones con IA y el asistente (con
  // «Guardar» y PIN), la clave (solo el Dueño) y el uso de hoy contra los topes (N14).
  import { onMount, untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import type { ClienteIA } from '../../lib/iaApi'
  import { crearClienteAsistente } from '../../lib/asistenteApi'
  import { estadoUsoIA, type Uso } from '../../lib/usoIA'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import AjusteLlave from './AjusteLlave.svelte'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
  import ClaveIA from './ClaveIA.svelte'
  import { mensajeDe, type GuardarSeccion, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    flags,
    guardar,
    clave,
  }: { flags: Configuracion['flags']; guardar: GuardarSeccion; clave?: { ia: ClienteIA; pedirPin: PedirPin } } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    return { modulo: flags.valores.ia_module_enabled === true, asistente: flags.valores.asistente_enabled === true }
  }

  let b = $state(untrack(inicial))
  const cambios = $derived.by(() => {
    const antes = inicial()
    const c: Record<string, unknown> = {}
    if (b.modulo !== antes.modulo) c.ia_module_enabled = b.modulo
    if (b.asistente !== antes.asistente) c.asistente_enabled = b.asistente
    return c
  })
  const cambio = $derived(Object.keys(cambios).length > 0)
  /** El asistente necesita las dos llaves (RF-82). */
  const asistente = $derived(b.modulo && b.asistente)
  let estado = $state('')
  let error = $state('')

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    try {
      estado = await guardar('flags', cambios)
      if (estado !== '') b = inicial()
    } catch (e) {
      error = mensajeDe(e)
    }
  }

  function prenderAsistente(si: boolean): void {
    b.asistente = si
    // Al prenderlo prende también las funciones con IA; apagarlo no las toca.
    if (si && editables.has('ia_module_enabled')) b.modulo = true
  }

  interface Fila {
    id: string
    nombre: string
    uso: Uso | null
  }
  let consultas = $state<Uso | null>(null)
  let boletas = $state<Uso | null>(null)
  let listas = $state<Uso | null>(null)
  let fondos = $state<Uso | null>(null)
  const filas = $derived<Fila[]>([
    { id: 'consultas', nombre: 'Consultas al asistente', uso: consultas },
    { id: 'boletas', nombre: 'Boletas leídas', uso: boletas },
    { id: 'listas', nombre: 'Listas de precios leídas', uso: listas },
    { id: 'fondos', nombre: 'Fotos sin fondo', uso: fondos },
  ])

  onMount(() => {
    void estadoUsoIA(api).then(
      (u) => ([boletas, listas, fondos] = [u.boletas, u.listas, u.fondos]),
      () => {},
    )
    void crearClienteAsistente(api)
      .estado()
      .then((s) => (consultas = { usadas: s.usadosHoy, tope: s.cupoDiario }))
      .catch(() => {})
  })
</script>

<SeccionConfig titulo="Asistente e IA">
  {#snippet accion()}
    <BotonGuardar inactivo={!cambio} onclick={() => void alGuardar()} />
  {/snippet}
  {#snippet avisos()}
    {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  <div class="flex w-full max-w-167.5 flex-col gap-3">
    <Panel titulo="Prender y apagar" class="shrink-0">
      {#if editables.has('ia_module_enabled')}
        <AjusteLlave
          prendida={b.modulo}
          onCambiar={(si) => (b.modulo = si)}
          titulo="Funciones con inteligencia artificial"
          detalle="Lectura de boletas y listas, quitar el fondo de las fotos y el asistente."
          testid="flag-ia_module_enabled"
        />
      {/if}
      {#if editables.has('asistente_enabled')}
        <AjusteLlave
          prendida={asistente}
          onCambiar={prenderAsistente}
          titulo="Asistente de consultas"
          detalle="Solo para el Dueño. Lee tus datos y arma borradores; nunca cambia nada solo."
          testid="flag-asistente_enabled"
        />
      {/if}
      <Aviso
        tipo="info"
        titulo="Qué sale de tu PC:"
        texto="tu pregunta y los datos que hacen falta para responderla (ventas, costos, márgenes), solo cuando preguntás. Las fotos de boletas, solo cuando tocás «Leer boleta»."
      />
      {#if !b.modulo}
        <Aviso tipo="apagado" titulo="Apagado." texto="El asistente y la lectura con IA no aparecen en el sistema." />
      {/if}
    </Panel>
    {#if clave}
      <ClaveIA ia={clave.ia} pedirPin={clave.pedirPin} />
    {/if}
    <Panel titulo="Uso y topes" class="shrink-0" testid="ia-uso">
      <Tabla
        etiqueta="Uso de hoy"
        columnas={[{ id: 'uso', titulo: 'Uso de hoy' }, { id: 'usado', titulo: 'Usado', derecha: true, ancho: 90 }, { id: 'tope', titulo: 'Tope', derecha: true, ancho: 90 }]}
        {filas}
        clave={(f: Fila) => f.id}
        class="shrink-0"
      >
        {#snippet celda(f: Fila, c)}
          {c.id === 'uso' ? f.nombre : ((c.id === 'usado' ? f.uso?.usadas : f.uso?.tope) ?? '—')}
        {/snippet}
      </Tabla>
      <p class="m-0 text-detalle text-tinta-suave">Los topes cuidan el gasto. Vuelven a cero a la medianoche.</p>
    </Panel>
  </div>
</SeccionConfig>
