// B-054: los respaldos de la base se reconocen por el código de SQLite (db.EsUnico / db.EsRegla) y siguen dando
// el error de dominio. Lo que no cubren las pruebas de servicio ni respaldo_test.go.
package sqlite_test

import (
	"errors"
	"fmt"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// B-054, RF-93.
func TestReglasBase_GrupoRepetido(t *testing.T) {
	b, repo := abrir(t)
	ctx, q := t.Context(), b.Escritor()
	if _, err := repo.InsertarGrupoPrecio(ctx, q, "Gaseosas", ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarGrupoPrecio(ctx, q, "GASEOSAS", ahora); !errors.Is(err, dominio.ErrGrupoRepetido) {
		t.Errorf("grupo repetido = %v; quiero ErrGrupoRepetido", err)
	}
}

// B-054, ADR 0068: nombre repetido y tope de modelos de cartel.
func TestReglasBase_ModeloCartel(t *testing.T) {
	b, repo := abrir(t)
	ctx, q := t.Context(), b.Escritor()
	if _, err := repo.InsertarModeloCartel(ctx, q, "Oferta", "<svg/>", 100, ahora); err != nil {
		t.Fatal(err)
	}
	_, err := repo.InsertarModeloCartel(ctx, q, "OFERTA", "<svg/>", 100, ahora)
	quiereModelo(t, err, "modelo_repetido")
	for i := 1; i < 20; i++ {
		if _, err := repo.InsertarModeloCartel(ctx, q, fmt.Sprintf("M%d", i), "<svg/>", 100, ahora); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := repo.InsertarModeloCartel(ctx, q, "Uno más", "<svg/>", 100, ahora); !errors.Is(err, dominio.ErrModelosCartelTope) {
		t.Errorf("tope = %v; quiero ErrModelosCartelTope", err)
	}
}

// B-054, RF-15: nombre repetido al subir y al volver a poner uno del sistema.
func TestReglasBase_ModeloEtiqueta(t *testing.T) {
	b, repo := abrir(t)
	ctx, q := t.Context(), b.Escritor()
	if _, err := repo.InsertarModeloEtiqueta(ctx, q, "Góndola", "<svg/>", 100, false, ahora); err != nil {
		t.Fatal(err)
	}
	_, err := repo.InsertarModeloEtiqueta(ctx, q, "góndola", "<svg/>", 100, false, ahora)
	quiereModelo(t, err, "modelo_repetido")

	var id int64
	var nombre string
	if err := b.Lector().QueryRowContext(ctx,
		"SELECT id, nombre FROM modelo_etiqueta WHERE fabrica IS NOT NULL ORDER BY id LIMIT 1").Scan(&id, &nombre); err != nil {
		t.Fatal(err)
	}
	if err := repo.BajaModeloEtiqueta(ctx, q, id, ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarModeloEtiqueta(ctx, q, nombre, "<svg/>", 100, false, ahora); err != nil {
		t.Fatal(err)
	}
	err = repo.RestaurarModeloEtiqueta(ctx, q, dominio.ModeloEtiqueta{ID: id, Nombre: nombre}, ahora)
	quiereModelo(t, err, "modelo_repetido")
}

// B-054: referencia, código genérico y sinónimo (índices de traducirUnico).
func TestReglasBase_IndicesUnicos(t *testing.T) {
	b, repo := abrir(t)
	ctx, q := t.Context(), b.Escritor()
	var cat int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT id FROM categoria ORDER BY id LIMIT 1").Scan(&cat); err != nil {
		t.Fatal(err)
	}
	precio := dinero.Centavos(100)
	alta := func(tipo dominio.Tipo, referencia, generico *string) error {
		p := dominio.Producto{
			DatosProducto: dominio.DatosProducto{Nombre: "Yerba", CategoriaID: cat, Tipo: tipo,
				Referencia: referencia, CodigoGenerico: generico},
			PrecioActualizadoEn: ahora, Activo: true, CreatedAt: ahora, UpdatedAt: ahora,
		}
		if tipo == dominio.TipoNormal {
			p.PrecioVentaCentavos = &precio
		} else {
			margen := dinero.PuntosBasicos(3000)
			p.MargenEstimadoPB = &margen
		}
		_, err := repo.InsertarProducto(ctx, q, p)
		return err
	}
	ref, gen := "7001", "09"
	if err := alta(dominio.TipoNormal, &ref, nil); err != nil {
		t.Fatal(err)
	}
	if err := alta(dominio.TipoNormal, &ref, nil); !errors.Is(err, dominio.ErrReferenciaRepetida) {
		t.Errorf("referencia = %v; quiero ErrReferenciaRepetida", err)
	}
	if err := alta(dominio.TipoPrecioLibre, nil, &gen); err != nil {
		t.Fatal(err)
	}
	if err := alta(dominio.TipoPrecioLibre, nil, &gen); !errors.Is(err, dominio.ErrCodigoGenericoRepetido) {
		t.Errorf("genérico = %v; quiero ErrCodigoGenericoRepetido", err)
	}
	d := dominio.DatosSinonimo{Termino: "birra", Tipo: dominio.SinonimoPalabra, Equivalente: "cerveza"}
	if _, err := repo.InsertarSinonimo(ctx, q, d, ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarSinonimo(ctx, q, d, ahora); !errors.Is(err, dominio.ErrSinonimoRepetido) {
		t.Errorf("sinónimo = %v; quiero ErrSinonimoRepetido", err)
	}
}

// B-054, RF-65: la boleta repetida la frena un trigger (0132), no un índice.
func TestReglasBase_BoletaRepetida(t *testing.T) {
	b, repo := abrir(t)
	ctx, q := t.Context(), b.Escritor()
	prov, err := repo.InsertarProveedor(ctx, q, dominio.DatosProveedor{Nombre: "Sur"}, ahora)
	if err != nil {
		t.Fatal(err)
	}
	const usuario = 1
	if _, err := q.ExecContext(ctx, `INSERT INTO usuario (id, nombre, rol, created_at, updated_at)
		VALUES (1, 'Dueño', 'DUENO', '2026-11-30T12:00:00.000Z', '2026-11-30T12:00:00.000Z')`); err != nil && !db.EsUnico(err) {
		t.Fatal(err)
	}
	archivo := "boletas/a.jpg"
	c := dominio.Compra{ProveedorID: prov, UsuarioID: usuario, Fecha: "2026-11-30", Origen: "BOLETA_IA",
		ArchivoPath: &archivo, CreatedAt: ahora}
	if _, err := repo.InsertarCompra(ctx, q, c, "k1"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarCompra(ctx, q, c, "k2"); !errors.Is(err, dominio.ErrBoletaYaCargada) {
		t.Errorf("boleta repetida = %v; quiero ErrBoletaYaCargada", err)
	}
}

func quiereModelo(t *testing.T, err error, codigo string) {
	t.Helper()
	var e *dominio.Error
	if !errors.As(err, &e) || e.Codigo != codigo {
		t.Errorf("error = %v; quiero el código %s", err, codigo)
	}
}
