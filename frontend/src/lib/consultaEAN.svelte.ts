// Consulta del EAN en el alta de producto (RF-12, T-DIS-22): con Enter en el código rellena solo los campos vacíos, anota de
// qué fuente vino cada dato y deja una foto sugerida. Estado de la ficha, sin DOM. Las respuestas viejas se descartan.
import type { ClienteEAN, OrigenEAN } from './ean'
import { rellenarDesdeEAN } from './ean'
import type { CamposProducto } from './formProducto'
import type { FotoAlta } from './fotoAlta.svelte'

export class ConsultaEAN {
  consultando = $state(false)
  /** De qué fuente vino cada campo autocompletado; el indicador se va si el usuario cambia el dato. */
  origen = $state<OrigenEAN>({})
  aviso = $state<string | null>(null)
  existenteId = $state<number | null>(null)
  private n = 0

  constructor(
    private readonly api: ClienteEAN,
    private readonly foto: FotoAlta,
  ) {}

  /** Devuelve adónde va el foco ('costo' o 'nombre'); null si la respuesta ya no vale. Un error sube a `alError`. */
  async consultar(codigo: string, campos: CamposProducto, alError: (e: unknown) => void): Promise<'costo' | 'nombre' | null> {
    const mia = ++this.n
    this.consultando = true
    this.aviso = null
    this.origen = {}
    this.foto.nuevaSugerencia(null)
    this.existenteId = null
    try {
      const r = await this.api.consultar(codigo)
      if (mia !== this.n) return null
      const rel = rellenarDesdeEAN({ nombre: campos.nombre, marca: campos.marca }, r)
      campos.nombre = rel.campos.nombre
      campos.marca = rel.campos.marca
      this.origen = rel.origen
      this.foto.sugerida = r.fotoSugerida
      this.existenteId = rel.productoExistenteId
      this.aviso =
        rel.aviso ?? (r.estado === 'no_encontrado' && rel.rellenados.length === 0 ? 'No encontramos datos de ese código. Cargalos a mano.' : null)
      return rel.foco === 'costo' ? 'costo' : 'nombre'
    } catch (e) {
      if (mia === this.n) alError(e)
      return null
    } finally {
      if (mia === this.n) this.consultando = false
    }
  }

  reiniciar(): void {
    this.origen = {}
  }
}
