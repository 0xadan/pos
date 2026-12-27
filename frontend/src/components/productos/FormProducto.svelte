<script lang="ts" module>
  export interface GuardadoParcial {
    titulo: string
    texto: string
    testid: string
    reintentar?: { texto: string; accion: () => void }
  }
</script>

<script lang="ts">
  // Alta y edición de producto (RF-12, RF-40, RF-93, CP-13, CP-77). Orquestador: estado, carga y guardado; lo visible de
  // la ficha (variante `panel`, a la derecha de la lista de Productos) está en CamposPanelProducto, y el alta desde Cargar
  // compra (variante `modal`, sin grupo, foto ni historial) en CamposModalProducto. El EAN del alta y la foto que espera
  // hasta crear el producto viven en lib/consultaEAN.svelte.ts y lib/fotoAlta.svelte.ts. El costo final va en
  // costo_centavos y el precio tal cual (RF-40). Grupo de precio (RF-93, ADR 0081): cambiar el precio o el costo de un
  // producto agrupado cambia todo el grupo y antes se confirma (ModalConfirmarGrupo, `confirmar_grupo`); en el alta se
  // elige un grupo o se crea uno nuevo (GrupoFichaProducto).
  import { onMount, tick, untrack } from 'svelte'
  import { crearVigia } from '../../lib/vigiaCambios'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { ConsultaEAN, textoContenido } from '../../lib/consultaEAN.svelte'
  import { indicadoresFuente, type ClienteEAN } from '../../lib/ean'
  import { CAMPOS_VACIOS, MENSAJE_CONTENIDO_INVALIDO, camposDesdeProducto, datosDesdeCampos, puedeSumarImpuestos, type CampoObligatorio, type CamposProducto } from '../../lib/formProducto'
  import { FotoAlta } from '../../lib/fotoAlta.svelte'
  import type { AvisoFoto } from '../../lib/fotoProducto'
  import { crearClienteFotos } from '../../lib/fotosApi'
  import { necesitaConfirmarGrupo, type EleccionGrupoAlta } from '../../lib/grupoPrecio'
  import { FichaGrupo } from '../../lib/fichaGrupo.svelte'
  import { crearProductoCompleto } from '../../lib/altaProducto'
  import { crearClienteGruposPrecio, esConfirmarGrupo } from '../../lib/gruposPrecioApi'
  import { fechaVence } from '../../lib/vencimiento'
  import { rubroDeCategoria } from '../../lib/productosVista'
  import type { Categoria, ClienteProductos, ControlStock, DatosProducto, Producto, Rubro, TipoProducto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import { STOCK_MINIMO_INICIAL } from '../../lib/stock'
  import { vistaFilaStock } from '../../lib/stockFicha'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import { pedirEtiquetasDeProductos } from '../../stores/eleccionEtiquetas.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import EtiquetaRubro from '../base/EtiquetaRubro.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { permitirSalida } from '../../stores/sinGuardar.svelte'
  import { crearClienteEtiquetas } from '../../lib/etiquetasApi'
  import { crearClienteFichaProducto } from '../../lib/fichaProductoApi'
  import { cambiosDeFicha } from '../../lib/fichaProductoVista'
  import { subirFotoDiferida, usarFotoSugeridaDiferida } from '../../lib/fotoProducto'
  import { textoPrecioCambiado } from '../../lib/productosVista'
  import AvisosFicha from './AvisosFicha.svelte'
  import Guardado from './Guardado.svelte'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import CamposModalProducto from './CamposModalProducto.svelte'
  import CamposPanelProducto from './CamposPanelProducto.svelte'
  import FotoProducto from './FotoProducto.svelte'
  import ModalAjustarStock from './ModalAjustarStock.svelte'
  import CodigosProducto from './CodigosProducto.svelte'
  import EstadoEAN from './EstadoEAN.svelte'
  import GrupoFichaProducto from './GrupoFichaProducto.svelte'
  import ModalConfirmarGrupo from './ModalConfirmarGrupo.svelte'
  import ModalControlStock from './ModalControlStock.svelte'
  import Vencimiento from './Vencimiento.svelte'

  interface Props {
    productoId: number | null
    codigoInicial?: string
    categorias: Categoria[]
    proveedores: Proveedor[]
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    alAbrir: (id: number) => void
    alCerrar: () => void
    /** Se llama al crear el producto; conCodigo es false si el código falló. */
    alCrear?: (p: Producto, conCodigo: boolean) => void
    textoVolver?: string
    /** 'panel' (ficha al lado de la lista de Productos) o 'modal' (alta desde Cargar compra). */
    variante?: 'panel' | 'modal'
    /** Se guardó o se creó el producto: la lista de la izquierda se vuelve a leer. */
    alGuardado?: () => void
    /** data-testid del modal. */
    testid?: string
    /** Para mostrar el rubro fijo de la categoría. */
    rubros?: Rubro[]
    /** Guardado a medias (P-Guardado-parcial): la pantalla lo muestra arriba de la lista y la ficha. */
    alParcial?: (p: GuardadoParcial | null, recargarFicha?: boolean) => void
  }
  let { productoId, codigoInicial = '', categorias, proveedores, productosApi, eanApi, alAbrir, alCerrar, alCrear, alGuardado, textoVolver = 'Volver a la lista', variante = 'modal', testid, rubros = [], alParcial }: Props = $props()


  const MENSAJE_NO_ENCONTRADO = 'No encontramos ese producto.'

  const TIPOS: readonly { id: TipoProducto; nombre: string }[] = [
    { id: 'NORMAL', nombre: 'Por unidad' },
    { id: 'PESABLE', nombre: 'Pesable (kg)' },
  ]
  // Los genéricos (precio libre) se crean y se cambian en Productos › Genéricos (FichaGenerico), no acá.

  // svelte-ignore state_referenced_locally
  let id = $state<number | null>(productoId)
  let producto = $state<Producto | null>(null)
  let campos = $state<CamposProducto>({ ...CAMPOS_VACIOS })
  // svelte-ignore state_referenced_locally
  let codigo = $state(codigoInicial)
  let guardando = $state(false)
  let error = $state<string | null>(null)
  /** Error del campo «Contenido neto» (RF-16): el del cliente o el 400 del contrato. */
  let errorContenido = $state<string | null>(null)
  /** U-094: el obligatorio que faltó al guardar, con el valor que tenía: al cambiarlo se borra solo. */
  let faltaCampo = $state<{ campo: CampoObligatorio; texto: string; valor: string } | null>(null)
  const valorDe = (c: CampoObligatorio): string =>
    c === 'nombre' ? campos.nombre.trim() : c === 'categoria' ? String(campos.categoriaId ?? '') : campos.tipo === 'PESABLE' ? campos.precioKg : campos.precio
  const falta = $derived(faltaCampo !== null && valorDe(faltaCampo.campo) === faltaCampo.valor ? faltaCampo : null)

  async function marcarFalta(campo: CampoObligatorio, texto: string): Promise<void> {
    faltaCampo = { campo, texto, valor: valorDe(campo) }
    await tick()
    if (campo === 'precio') bloque?.enfocarPrecio()
    else if (campo === 'nombre') campoNombre?.focus()
    else document.getElementById('prod-categoria')?.focus()
  }
  let ok = $state<string | null>(null)
  // Cambios sin guardar: salir de la ficha pregunta antes (no en el modal de la caja).
  const vigia = crearVigia()
  /** No se pudo leer el producto de la ficha (no existe o no hay red). */
  let errorCarga = $state<string | null>(null)
  let versionHistorial = $state(0)
  /** Aviso de la tarjeta «Foto» (RF-56), arriba de la ficha, con ✕. */
  let avisoFoto = $state<AvisoFoto | null>(null)
  let campoCodigo = $state<HTMLInputElement>()
  let campoNombre = $state<HTMLInputElement>()
  let bloque = $state<ReturnType<typeof BloquePrecioProducto>>()
  let codigos = $state<ReturnType<typeof CodigosProducto>>()
  let grupoFicha = $state<ReturnType<typeof GrupoFichaProducto>>()
  let vence = $state<ReturnType<typeof Vencimiento>>()

  let stockInicial = $state('')
  /** «Avisar cuando queden» (stock mínimo en unidades o kg enteros; vacío = no avisa). */
  let stockMinimo = $state('')
  /** P-Producto-nuevo: la casilla viene marcada (solo la ve el alta de la ficha, no la ventana de Cargar compra). */
  let imprimirEtiqueta = $state(true)
  let parcial = $state<GuardadoParcial | null>(null)
  let ajustando = $state(false)
  /** Confirmación de «Dar de baja» y guarda contra el doble clic. */
  let confirmandoBaja = $state(false)
  let cambiandoActivo = $state(false)

  const gruposApi = crearClienteGruposPrecio(api)
  const grupo = new FichaGrupo(gruposApi)
  const foto = new FotoAlta()
  // svelte-ignore state_referenced_locally
  const ean = new ConsultaEAN(eanApi, foto)
  const fotos = crearClienteFotos(api)
  const fichaApi = crearClienteFichaProducto(api)
  const etiquetasApi = crearClienteEtiquetas(api)
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  // RN-21: la ficha del Cajero (o sin cargar el operador) es de solo lectura y sin costos ni márgenes (POST/PUT exigen costo: no podría guardar).
  const conFicha = $derived(variante !== 'modal')
  const soloLectura = $derived(conFicha && !esDueno)
  // RN-21: el costo, los impuestos y el margen son solo del Dueño; el cálculo lo hace la API (BloquePrecioProducto).
  const verCosto = $derived(puedeSumarImpuestos(operador.estado.rol) && !soloLectura)
  const rubro = $derived(rubroDeCategoria(campos.categoriaId, categorias, rubros))
  const titulo = $derived(id === null ? 'Producto nuevo' : (producto?.nombre ?? 'Producto'))
  const fuentesEAN = $derived(indicadoresFuente(ean.origen, { nombre: campos.nombre, marca: campos.marca, contenido: textoContenido(campos) }))
  const hayEstadoEAN = $derived(ean.consultando || fuentesEAN.length > 0 || ean.aviso !== null || ean.existenteId !== null)
  const grupoId = $derived(producto?.grupoPrecio?.id ?? null)
  const vistaStock = $derived(
    vistaFilaStock({ global: conFicha && stockGlobal.activo, producto: conFicha ? producto : null, categorias, duenoVerificado: conFicha && operador.duenoVerificado }),
  )

  function textoMinimo(p: Producto): string {
    return p.stockMinimo == null ? '' : String(p.stockMinimo)
  }

  /** «1,250» → 1250 milésimas; null si no se entiende. */
  function milesimasDe(texto: string): number | null {
    const m = /^(\d{1,7})(?:[.,](\d{1,3}))?$/.exec(texto.trim())
    return m === null ? null : Number(m[1]) * 1000 + Number((m[2] ?? '').padEnd(3, '0'))
  }

  /** «Avisar cuando queden» sin tocar la red si no se entiende. */
  async function guardarMinimo(pid: number): Promise<string | null> {
    const t = stockMinimo.trim()
    if (t !== '' && !/^\d{1,7}$/.test(t)) return 'Avisar en: poné un número entero.'
    try {
      await fichaApi.fijarStockMinimo(pid, t === '' ? null : Number(t))
      return null
    } catch (e) {
      return `El aviso de stock no se guardó: ${mensajeError(e)}`
    }
  }

  function poneParcial(p: GuardadoParcial | null, recargarFicha = false): void {
    parcial = p
    alParcial?.(p, recargarFicha)
  }

  /** La foto del alta que no se pudo guardar se puede volver a intentar sin rehacer el producto. */
  function parcialDeFoto(pid: number, pendiente: Blob | null, codigoSugerida: string | null): void {
    poneParcial({
      titulo: 'Se guardaron los datos y el precio, pero no la foto.',
      texto: 'El producto ya se puede vender. Probá subir la foto de nuevo.',
      testid: 'foto-aviso',
      reintentar: {
        texto: 'Reintentar la foto',
        accion: () => {
          void (async () => {
            const r = pendiente !== null ? await subirFotoDiferida(fotos, pid, pendiente) : codigoSugerida !== null ? await usarFotoSugeridaDiferida(fotos, pid, codigoSugerida) : null
            if (r === null) return
            if (r.aviso !== null) return parcialDeFoto(pid, pendiente, codigoSugerida)
            poneParcial(null, true)
            if (producto) producto = { ...producto, fotoUrl: r.fotoUrl }
            alGuardado?.()
          })()
        },
      },
    })
  }

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargar(pid: number): Promise<void> {
    try {
      const p = await productosApi.ver(pid)
      producto = p
      campos = camposDesdeProducto(p)
      stockMinimo = textoMinimo(p)
    } catch (e) {
      // Sin el producto no hay nada que editar: se ve el error con «Volver a la lista» y sin formulario.
      if (producto === null && conFicha) errorCarga = e instanceof ErrorApi && e.estado === 404 ? MENSAJE_NO_ENCONTRADO : mensajeError(e)
      else error = mensajeError(e)
    }
  }

  // El detalle del grupo (hermanos con código y precio) es del Dueño: alimenta el aviso ámbar y la confirmación (CP-77).
  $effect(() => grupo.seguir(grupoId, esDueno && conFicha))

  function elegirGrupoAlta(e: EleccionGrupoAlta | null): void {
    if (grupo.elegirAlta(e, campos)) bloque?.reiniciar()
  }

  async function consultarEAN(): Promise<void> {
    const c = codigo.trim()
    if (c === '' || id !== null) return
    error = null
    const foco = await ean.consultar(c, campos, (e) => (error = mensajeError(e)))
    if (foco === null) return
    await tick()
    if (foco === 'costo') bloque?.enfocarPrecio()
    else campoNombre?.focus()
  }

  /** Lectura del lector (RN-15): llena el código principal si está vacío (y en el alta consulta el EAN); si no, el renglón vacío de «Otro código o pack». */
  export function recibirLectura(c: string): void {
    if ((id !== null || codigo.trim() !== '') && codigos !== undefined) {
      void codigos.recibirLectura(c)
      return
    }
    codigo = c
    if (id === null) void consultarEAN()
  }

  async function enviar(datos: DatosProducto, confirmarGrupo: boolean): Promise<boolean> {
    guardando = true
    grupo.pendiente = null
    try {
      if (id === null) {
        const pendiente = foto.pendiente
        const codigoSugerida = foto.sugeridaElegida ? (foto.sugerida?.codigo ?? null) : null
        const conStock = altaConStock
        const r = await crearProductoCompleto({ productosApi, gruposApi, fotos, foto, datos, codigo, grupo: grupo.alta, mensaje: mensajeError })
        const creado = r.producto
        const errores: string[] = r.error === null ? [] : [r.error]
        ean.reiniciar()
        grupo.alta = null
        if (conStock && stockInicial.trim() !== '') {
          const cantidad = milesimasDe(stockInicial)
          if (cantidad === null) errores.push('El stock inicial no es un número.')
          else
            await fichaApi.fijarStockInicial(creado.id, cantidad).catch((e) => {
              errores.push(`El stock inicial no se guardó: ${mensajeError(e)}`)
            })
        }
        if (conStock && stockMinimo.trim() !== '') {
          const m = await guardarMinimo(creado.id)
          if (m !== null) errores.push(m)
        }
        const venceAlta = vence?.textoNuevo() ?? null
        if (venceAlta !== null) {
          try {
            await productosApi.cambiarVencimiento(creado.id, venceAlta)
            creado.venceEl = venceAlta
          } catch (e) {
            errores.push(`La fecha de vencimiento no se guardó: ${mensajeError(e)}`)
          }
        }
        stockInicial = ''
        // Los renglones de «Otro código o pack» se guardan ahora que el producto existe.
        const errorCodigos = codigos ? await codigos.guardarAlta(creado.id) : null
        if (errorCodigos !== null) errores.push(errorCodigos)
        // Sin precio fijo (genérico) no hay etiqueta; el alta desde Cargar compra no tiene la casilla.
        if (imprimirEtiqueta && conFicha && creado.tipo !== 'PRECIO_LIBRE') {
          try {
            const etiqueta = await etiquetasApi.agregarProducto(creado.id)
            const impresion = await etiquetasApi.imprimir([etiqueta.id])
            if (impresion.fallidaId !== null) errores.push(`La etiqueta no se imprimió: ${impresion.mensaje}`)
          } catch (e) {
            errores.push(`La etiqueta no se imprimió: ${mensajeError(e)}`)
          }
        }
        // Después del código y del stock: así la ficha ya los trae al aparecer.
        producto = conStock ? await productosApi.ver(creado.id).catch(() => creado) : creado
        id = creado.id
        stockMinimo = textoMinimo(producto)
        campos = camposDesdeProducto(producto)
        if (errores.length > 0) error = errores.join(' ')
        // Guardado a medias: lo dice el aviso de arriba, no además «✓ Guardado».
        if (r.avisoFoto === null) ok = 'Producto guardado.'
        vigia.limpiar()
        if (r.avisoFoto !== null) parcialDeFoto(creado.id, pendiente, codigoSugerida)
        alCrear?.(creado, r.error === null && errorCodigos === null)
        alGuardado?.()
      } else {
        const minimoCambiado = vistaStock.ajustar && producto !== null && stockMinimo.trim() !== textoMinimo(producto)
        const minimoNuevo = stockMinimo
        producto = await productosApi.modificar(id, confirmarGrupo ? { ...datos, confirmarGrupo: true } : datos)
        campos = camposDesdeProducto(producto)
        ok = 'Cambios guardados.'
        vigia.limpiar()
        stockMinimo = minimoNuevo
        if (minimoCambiado) {
          const m = await guardarMinimo(id)
          if (m !== null) {
            error = m
            ok = null
          } else producto = { ...producto, stockMinimo: minimoNuevo.trim() === '' ? null : Number(minimoNuevo.trim()) }
        } else stockMinimo = textoMinimo(producto)
        // La fecha de vencimiento va con el «Guardar» general (el Dueño no tiene botón propio); si falla, el error queda en su campo.
        if (esDueno && vence && !(await vence.guardarSiCambio())) ok = null
        // Los códigos van con el mismo «Guardar»: si uno falla, el resto de la ficha ya quedó guardado.
        const errorCodigos = codigos ? await codigos.guardar() : null
        if (errorCodigos !== null) {
          error = errorCodigos
          ok = null
        }
        if (confirmarGrupo) grupo.version++
        alGuardado?.()
      }
      bloque?.reiniciar(id !== null)
      versionHistorial++
      return error === null
    } catch (e) {
      const m = mensajeError(e)
      // El 400 del contrato sobre el contenido va en su campo.
      if (m === MENSAJE_CONTENIDO_INVALIDO) errorContenido = m
      else if (id !== null && !confirmarGrupo && esConfirmarGrupo(e)) grupo.pendiente = datos
      else error = m
      return false
    } finally {
      guardando = false
    }
  }

  /** «Sacarlo del grupo y cambiar solo este»: primero sale del grupo y después se guarda como un producto suelto. */
  async function sacarYCambiar(datos: DatosProducto): Promise<void> {
    const g = producto?.grupoPrecio
    if (id === null || !g || guardando) return
    guardando = true
    error = null
    grupo.pendiente = null
    try {
      await gruposApi.sacar(g.id, id)
      if (producto) producto = { ...producto, grupoPrecio: null }
      grupo.version++
    } catch (e) {
      error = mensajeError(e)
      guardando = false
      return
    }
    await enviar(datos, false)
  }

  /** Devuelve true si quedó todo guardado. */
  async function guardar(ev?: SubmitEvent): Promise<boolean> {
    ev?.preventDefault()
    ev?.stopPropagation()
    if (guardando || !(vence?.completa() ?? true)) return false
    error = errorContenido = ok = null
    faltaCampo = null
    poneParcial(null)
    guardando = true
    // Grupo de precio elegido, creado o sacado en la ficha: se aplica primero y la ficha toma el precio y el costo del grupo.
    if (id !== null && grupoFicha?.haCambiado()) {
      const errorGrupo = await grupoFicha.guardar()
      const antes = producto === null ? null : camposDesdeProducto(producto)
      const sinTocar =
        antes !== null &&
        campos.precio === antes.precio &&
        campos.costo === antes.costo &&
        campos.costoIvaPb === antes.costoIvaPb &&
        campos.costoOtrosPb === antes.costoOtrosPb &&
        campos.impuestosIds?.join() === antes.impuestosIds?.join()
      try {
        const p = await productosApi.ver(id)
        if (sinTocar) {
          const c = camposDesdeProducto(p)
          campos.precio = c.precio
          campos.costo = c.costo
          campos.impuestosIds = c.impuestosIds
          campos.costoIvaPb = c.costoIvaPb
          campos.costoOtrosPb = c.costoOtrosPb
          bloque?.reiniciar(true)
        }
        // Con algo a medio cambiar no se reinicia: siguen los impuestos elegidos y el precio que se esté calculando.
        producto = p
        grupo.version++
        versionHistorial++
      } catch (e) {
        error = mensajeError(e)
      }
      if (errorGrupo !== null) {
        error = errorGrupo
        guardando = false
        return false
      }
    }
    // El costo que se guarda es el final (con los impuestos que sumó la API); espera el cálculo si está en curso.
    const costo = (await bloque?.costoAGuardar()) ?? { ok: true as const, costo: campos.costo }
    const r = costo.ok ? datosDesdeCampos({ ...campos, costo: costo.costo }) : { ok: false as const, error: costo.error }
    // RF-92: si al costo le faltaba sumar impuestos, la ficha recuerda el costo sin impuestos y cuáles se tildaron.
    if (r.ok && costo.ok && 'netoCentavos' in costo && costo.netoCentavos !== undefined) {
      if ((costo.ivaPb ?? 0) > 0 || (costo.otrosPb ?? 0) > 0) {
        r.datos.costoNetoCentavos = costo.netoCentavos
        r.datos.costoIvaPb = costo.ivaPb
        r.datos.costoOtrosImpuestosPb = costo.otrosPb
      }
    }
    if (!r.ok) {
      guardando = false
      if ('campo' in r && r.campo === 'contenido') errorContenido = r.error
      else if ('campo' in r && r.campo && r.campo !== 'contenido') void marcarFalta(r.campo, r.error)
      else error = r.error
      return false
    }
    // CP-77: cambiar el precio o el costo de un producto agrupado cambia todo el grupo: se confirma antes.
    const antes = { precioCentavos: producto?.precioVentaCentavos ?? null, costoCentavos: producto?.costoCentavos ?? null }
    if (id !== null && necesitaConfirmarGrupo(producto?.grupoPrecio ?? null, antes, { precioCentavos: r.datos.precioVentaCentavos, costoCentavos: r.datos.costoCentavos })) {
      guardando = false
      grupo.pendiente = r.datos
      return false
    }
    return enviar(r.datos, false)
  }

  /** Dar de baja pide confirmar; reactivar no. */
  function pedirCambioActivo(): void {
    if (cambiandoActivo || producto === null) return
    if (producto.activo) confirmandoBaja = true
    else void cambiarActivo()
  }

  /** Baja o reactivación: después solo se relee `activo`, sin pisar lo que se esté editando en la ficha. */
  async function cambiarActivo(): Promise<void> {
    if (id === null || producto === null || cambiandoActivo) return
    cambiandoActivo = true
    error = null
    try {
      if (producto.activo) await productosApi.baja(id)
      else await productosApi.reactivar(id)
      const p = await productosApi.ver(id)
      if (producto !== null) producto = { ...producto, activo: p.activo }
      grupo.version++
      alGuardado?.()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      cambiandoActivo = false
      confirmandoBaja = false
    }
  }

  /** «Stock de …» (T-NUE-27): se guarda en el momento, sobre lo que ya está guardado; lo que se está editando no se toca. */
  let guardandoControl = $state(false)
  async function guardarControlStock(control: ControlStock): Promise<void> {
    if (id === null || producto === null || guardandoControl) return
    const r = datosDesdeCampos(camposDesdeProducto(producto))
    if (!r.ok) {
      error = r.error
      return
    }
    const p = producto
    // La ficha muestra el costo sin impuestos (RF-92); acá va el final, tal como está guardado.
    r.datos.costoCentavos = p.costoCentavos
    if (p.costoNetoCentavos != null) {
      r.datos.costoNetoCentavos = p.costoNetoCentavos
      r.datos.costoImpuestosIds = p.costoImpuestosIds
      r.datos.costoIvaPb = p.costoIvaPb
      r.datos.costoOtrosImpuestosPb = p.costoOtrosImpuestosPb
    }
    r.datos.controlStock = control
    guardandoControl = true
    error = null
    try {
      producto = await productosApi.modificar(id, r.datos)
      controlAbierto = false
      if (!p.controlaStockEfectivo) await proponerMinimo()
      alGuardado?.()
    } catch (e) {
      controlAbierto = false
      error = mensajeError(e)
    } finally {
      guardandoControl = false
    }
  }
  let controlAbierto = $state(false)

  /** El primer aviso de stock de un producto que recién se controla; con uno guardado o escrito no toca nada. */
  async function proponerMinimo(): Promise<void> {
    if (id === null || producto === null || !producto.controlaStockEfectivo || producto.stockMinimo != null || stockMinimo.trim() !== '') return
    try {
      await fichaApi.fijarStockMinimo(id, STOCK_MINIMO_INICIAL)
      producto = { ...producto, stockMinimo: STOCK_MINIMO_INICIAL }
      stockMinimo = String(STOCK_MINIMO_INICIAL)
    } catch {
      // Es solo una propuesta: el campo queda vacío y se puede escribir.
    }
  }

  async function releerStock(): Promise<number> {
    const p = await productosApi.ver(id!)
    if (producto !== null) producto = { ...producto, stockMilesimas: p.stockMilesimas, controlaStockEfectivo: p.controlaStockEfectivo }
    return p.stockMilesimas ?? 0
  }

  const categoriaElegida = $derived(categorias.find((c) => c.id === campos.categoriaId) ?? null)
  const altaConStock = $derived(stockGlobal.activo && campos.tipo !== 'PRECIO_LIBRE' && categoriaElegida?.controlaStock === true)
  // Al empezar a controlar un producto se propone un aviso (propuesta 0149); si se borra, no se vuelve a poner.
  let minimoPropuesto = false
  $effect(() => {
    if (id !== null || !altaConStock || minimoPropuesto) return
    minimoPropuesto = true
    untrack(() => {
      if (stockMinimo.trim() === '') stockMinimo = String(STOCK_MINIMO_INICIAL)
    })
  })
  const contenidoTexto = $derived(campos.contenido.trim() !== '' ? `${campos.contenido.trim()} ${campos.unidadContenido === 'ML' ? 'ml' : 'g'}` : '')
  const subTitulo = $derived(
    id === null ? 'Completá el nombre, el precio y la categoría para guardarlo.' : [rubro, categoriaElegida?.nombre ?? '', campos.marca.trim(), contenidoTexto].filter((x) => x !== '').join(' · '),
  )
  const notaPrecio = $derived.by(() => {
    const t = producto === null ? '' : textoPrecioCambiado(producto.precioActualizadoEn)
    return t === '' ? '' : `Cambió ${t}`
  })

  const nombres = {
    categoria: (i: number | null) => categorias.find((c) => c.id === i)?.nombre ?? '',
    proveedor: (i: number | null) => proveedores.find((p) => p.id === i)?.nombre ?? '',
  }

  /** Lo cambiado respecto de lo guardado, para la marca «Cambios sin guardar» y la ventana al salir. */
  const cambios = $derived(producto === null || soloLectura ? [] : cambiosDeFicha(camposDesdeProducto(producto), campos, nombres))
  const otrosCambios = $derived(
    producto === null || soloLectura
      ? []
      : [
          ...(vistaStock.ajustar && stockMinimo.trim() !== textoMinimo(producto)
            ? [{ rotulo: 'Avisar en', enFrase: { articulo: 'el' as const, nombre: 'aviso de stock' }, antes: textoMinimo(producto) || '—', despues: stockMinimo.trim() || '—' }]
            : []),
          ...(vence?.haCambiado() ? [{ rotulo: 'Vencimiento', enFrase: { articulo: 'la' as const, nombre: 'fecha de vencimiento' }, antes: fechaVence(producto.venceEl), despues: fechaVence(vence.textoNuevo()) }] : []),
          ...(codigos?.haCambiado() ? [{ rotulo: 'Códigos de barras', enFrase: { articulo: 'los' as const, nombre: 'códigos' }, antes: '—', despues: 'cambiados' }] : []),
          ...(grupoFicha?.haCambiado() ? [{ rotulo: 'Grupo de precio', enFrase: { articulo: 'el' as const, nombre: 'grupo de precio' }, antes: producto.grupoPrecio?.nombre ?? 'Sin grupo', despues: 'cambiado' }] : []),
        ],
  )
  const sucio = $derived(cambios.length + otrosCambios.length > 0)

  /** Lo que pregunta «Hay cambios sin guardar» al salir. */
  function hayCambios(): boolean {
    if (id === null) return vigia.sucio || (codigos?.haCambiado() ?? false)
    if (soloLectura) return vence?.haCambiado() ?? false
    return sucio
  }

  onMount(() =>
    anotarSinGuardar(hayCambios, () => ({
      nombre: producto?.nombre ?? (campos.nombre.trim() || 'el producto nuevo'),
      cambios: [...cambios, ...otrosCambios],
      guardar: async () => {
        if (soloLectura) return (await vence?.guardarSiCambio()) ?? true
        const bien = await guardar()
        if (bien) permitirSalida(window.location.hash)
        return bien
      },
    })),
  )

  onMount(() => {
    void stockGlobal.cargar()
    if (id !== null) void cargar(id)
    else {
      campoCodigo?.focus()
      if (codigo.trim() !== '') void consultarEAN()
    }
  })
</script>

{#snippet estadoEAN()}
  <EstadoEAN consultando={ean.consultando} fuentes={fuentesEAN} aviso={ean.aviso} existenteId={ean.existenteId} {alAbrir} />
{/snippet}

{#snippet fotoFicha()}
  {#if id === null}
    <FotoProducto
      productoId={null}
      fotoUrl={foto.vista}
      nombre={campos.nombre.trim()}
      {esDueno}
      alCambiar={() => {}}
      alAviso={(a) => (avisoFoto = a)}
      alElegirDiferida={(f, v) => foto.elegirDiferida(f, v)}
      sugerida={foto.sugerida}
      sugeridaElegida={foto.sugeridaElegida}
      atribucion={foto.sugeridaElegida ? foto.sugerida : null}
      alUsarSugerida={() => foto.usarSugerida()}
    />
  {:else if producto !== null}
    <FotoProducto
      productoId={id}
      fotoUrl={producto.fotoUrl}
      nombre={producto.nombre}
      {esDueno}
      atribucion={producto.fotoAtribucion ?? null}
      alCambiar={(u, conserva, nueva) => {
        if (producto) producto = { ...producto, fotoUrl: u, fotoAtribucion: nueva ?? (conserva ? (producto.fotoAtribucion ?? null) : null) }
        poneParcial(null)
        alGuardado?.()
      }}
      alAviso={(a) => (avisoFoto = a)}
    />
  {/if}
{/snippet}

{#snippet modalGrupo()}
  {#if grupo.pendiente !== null && producto?.grupoPrecio}
    {@const datos = grupo.pendiente}
    <ModalConfirmarGrupo
      nombreGrupo={producto.grupoPrecio.nombre}
      cantidad={producto.grupoPrecio.cantidadProductos}
      nombreProducto={producto.nombre}
      alSacarYCambiar={() => void sacarYCambiar(datos)}
      nuevoPrecioCentavos={datos.precioVentaCentavos !== producto.precioVentaCentavos ? datos.precioVentaCentavos : null}
      nuevoCostoCentavos={datos.costoCentavos !== producto.costoCentavos ? datos.costoCentavos : null}
      filas={(grupo.detalle?.productos ?? []).map((h) => ({ id: h.id, nombre: h.nombre, codigo: h.codigoPrincipal, antesCentavos: h.precioVentaCentavos, antesCostoCentavos: h.costoCentavos }))}
      alConfirmar={(mandar) => void enviar(mandar ? datos : { ...datos, mandarEtiquetas: false }, true)}
      alCancelar={() => (grupo.pendiente = null)}
      ocupado={guardando}
    />
  {/if}
{/snippet}

{#if errorCarga !== null}
  <section class="rounded-bloque border border-linea bg-superficie p-3" aria-label="Ficha del producto">
    <Aviso tipo="error" titulo={errorCarga} rol="alert" testid="producto-error-carga" accion={{ texto: textoVolver, onclick: alCerrar }} />
  </section>
{:else if variante === 'panel'}
  <section class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie text-texto" aria-label="Ficha del producto" data-testid="ficha-panel">
    <header class="flex shrink-0 flex-wrap items-center gap-2 border-b border-linea px-3.5 py-2">
      <div class="min-w-0 flex-1">
        <h2 id="titulo-producto" class="m-0 truncate text-pantalla font-extrabold tracking-[-0.01em]">{titulo}</h2>
        <p class="m-0 flex min-w-0 items-center gap-1.5 text-control text-tinta-suave">
          {#if rubro}<EtiquetaRubro {rubro} tamano={16} />{/if}<span class="truncate">{subTitulo}</span>
        </p>
      </div>
      {#if id !== null}
        <Boton icono="impresora" data-testid="ficha-etiqueta" onclick={() => pedirEtiquetasDeProductos([id!])}>Etiqueta</Boton>
      {/if}
      <Guardado visible={ok !== null && !sucio} testid="producto-guardado" />
      {#if soloLectura}
        {#if id !== null}
          <Boton variante="principal" icono="listo" data-testid="vence-boton" disabled={!(vence?.haCambiado() ?? false)} onclick={() => void vence?.guardarSiCambio()}>Guardar la fecha</Boton>
        {/if}
      {:else}
        {#if sucio}<span class="flex items-center gap-1.5 text-control font-bold text-atencion" role="status" data-testid="cambios-sin-guardar"><span aria-hidden="true" class="size-2 rounded-full bg-atencion"></span>Cambios sin guardar</span>{/if}
        {#if id === null}<Boton data-testid="alta-descartar" onclick={alCerrar}>Descartar</Boton>{/if}
        <!-- P-Guardado-parcial: sin nada para guardar, el botón queda claro y con borde de puntos. -->
        <Boton variante="principal" icono="listo" type="submit" form="form-producto" disabled={guardando || (id !== null && !sucio)}
          class="disabled:border-dashed! disabled:border-borde-control! disabled:bg-fondo! disabled:text-tinta-suave! disabled:opacity-100!">{guardando ? 'Guardando…' : 'Guardar'}</Boton>
      {/if}
    </header>
    {#if error || avisoFoto || (parcial !== null && alParcial === undefined)}
      <div class="flex shrink-0 flex-col gap-2 px-3.5 pt-2.5">
        <AvisosFicha bind:error bind:avisoFoto />
        {#if parcial !== null && alParcial === undefined}
          <Aviso tipo="atencion" titulo={parcial.titulo} texto={parcial.texto} testid={parcial.testid} />
        {/if}
      </div>
    {/if}
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <form
      id="form-producto"
      class="flex min-h-0 flex-1 flex-col"
      aria-labelledby="titulo-producto"
      use:vigia.vigilar
      onsubmit={(ev) => void guardar(ev)}
      onkeydown={(ev) => {
        // Enter en una ventana abierta desde la ficha no guarda la ficha.
        if (ev.key === 'Enter' && ev.target instanceof HTMLInputElement && ev.target.closest('[role="dialog"]') !== null) ev.preventDefault()
      }}
    >
      <CamposPanelProducto
        bind:campos bind:codigo bind:campoCodigo bind:campoNombre bind:bloque bind:codigos bind:grupoFicha bind:vence bind:stockInicial bind:stockMinimo bind:imprimirEtiqueta
        {id} {producto} {categorias} {proveedores} {productosApi} {gruposApi}
        {verCosto} {soloLectura} {esDueno} {guardando} {errorContenido} {falta} {hayEstadoEAN} {estadoEAN}
        consultarEAN={() => void consultarEAN()}
        grupoAlta={grupo.alta}
        alElegirGrupoAlta={elegirGrupoAlta}
        hermanos={grupo.detalle?.productos ?? null}
        alGuardarVence={(p) => producto && (producto = { ...producto, venceEl: p.venceEl })}
        alBorrarErrorContenido={() => (errorContenido = null)}
        {vistaStock}
        onControlStock={() => (controlAbierto = true)}
        onAjustar={() => (ajustando = true)}
        {altaConStock}
        {versionHistorial}
        {notaPrecio}
        foto={fotoFicha}
        onBaja={pedirCambioActivo}
      />
    </form>
  </section>
  {#if confirmandoBaja && producto !== null}
    <Ventana titulo="¿Dar de baja {producto.nombre}?" onCerrar={() => (confirmandoBaja = false)} cerrarDeshabilitado={cambiandoActivo} tamano="max-w-105" testid="modal-baja-producto">
      <p class="m-0 text-control">No se va a poder vender ni aparece en la búsqueda. Las ventas viejas no cambian y lo podés reactivar desde «De baja».</p>
      {#if producto.grupoPrecio}
        <Aviso tipo="atencion" titulo="Está en el grupo «{producto.grupoPrecio.nombre}»." texto="Al darlo de baja sale del grupo." />
      {/if}
      {#snippet pie()}
        <Boton data-testid="baja-cancelar" data-foco-inicial disabled={cambiandoActivo} onclick={() => (confirmandoBaja = false)}>Volver</Boton>
        <Boton variante="peligro" data-testid="baja-confirmar" disabled={cambiandoActivo} onclick={() => void cambiarActivo()}>{cambiandoActivo ? 'Dando de baja…' : 'Dar de baja'}</Boton>
      {/snippet}
    </Ventana>
  {/if}
  {#if ajustando && id !== null && producto !== null}
    <ModalAjustarStock
      productoId={id}
      nombre={producto.nombre}
      pesable={producto.tipo === 'PESABLE'}
      stockActualMilesimas={producto.stockMilesimas ?? 0}
      releerStock={releerStock}
      onCerrar={() => (ajustando = false)}
      onHecho={() => {
        ajustando = false
        const primeraVez = (producto?.stockMilesimas ?? 0) === 0
        void releerStock()
          .then(() => (primeraVez ? proponerMinimo() : undefined))
          .catch(() => {})
      }}
    />
  {/if}
  {@render modalGrupo()}
  {#if controlAbierto && producto !== null}
    <ModalControlStock
      nombre={producto.nombre}
      control={producto.controlStock ?? (producto.controlaStock ? 'siempre' : 'categoria')}
      categoria={categoriaElegida === null ? null : { nombre: categoriaElegida.nombre, controlaStock: producto.categoriaControlaStock ?? categoriaElegida.controlaStock }}
      onGuardar={(v) => void guardarControlStock(v)}
      onCerrar={() => (controlAbierto = false)}
      ocupado={guardandoControl}
    />
  {/if}
{:else}
  <!-- Alta desde Cargar compra: Esc lo resuelve quien la abre (con «Elegir producto» debajo, cierra solo esta). -->
  <Ventana titulo="Nuevo producto" onCerrar={alCerrar} tamano="max-w-195" ariaCerrar={textoVolver} testidCerrar="marco-modal-cerrar" {testid} escCierra={false} cuidaFoco="gestion">
    <form id="form-producto-modal" class="contents" onsubmit={(ev) => void guardar(ev)}>
      <AvisosFicha bind:error bind:avisoFoto />
      <CamposModalProducto
        bind:campos bind:codigo bind:campoCodigo bind:campoNombre bind:bloque
        {falta} {categorias} {proveedores} {productosApi} {verCosto} tipos={TIPOS} {hayEstadoEAN} {estadoEAN}
        consultarEAN={() => void consultarEAN()}
      />
    </form>
    {#snippet pie()}
      <Guardado visible={ok !== null} testid="producto-guardado" />
      <Boton variante="principal" icono="listo" type="submit" form="form-producto-modal" disabled={guardando}>{guardando ? 'Guardando…' : 'Guardar'}</Boton>
    {/snippet}
  </Ventana>
{/if}
