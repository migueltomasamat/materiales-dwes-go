package feature_test

import (
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/domain"
	"app/handlers/apitokens"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestDominioReferenciaCatastralYPrecioM2(t *testing.T) {
	ref, err := domain.ParseReferenciaCatastral("  9872023vh5797s0001wx ")
	if err != nil {
		t.Fatalf("referencia válida rechazada: %v", err)
	}
	if ref.String() != "9872023VH5797S0001WX" {
		t.Fatalf("normalización incorrecta: %s", ref.String())
	}

	if _, err := domain.ParseReferenciaCatastral("CORTA"); !errors.Is(err, domain.ErrReferenciaCatastralInvalida) {
		t.Fatalf("esperado ErrReferenciaCatastralInvalida, obtenido %v", err)
	}

	pm2, err := domain.PrecioPorMetroCuadrado(250000, 100)
	if err != nil || pm2 != 2500 {
		t.Fatalf("precio/m2 incorrecto: %d, err=%v", pm2, err)
	}
}

func TestListarInmueblesFiltraYPrecargaRelaciones(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	agente := client.Create(factories.User)
	prov := client.Create(factories.Provincia)
	ciudad := models.Ciudad{ProvinciaID: prov.ID, Nombre: "Alicante", CodigoPostal: "03001"}
	if err := model.Create(ctx, &ciudad); err != nil {
		t.Fatal(err)
	}

	piso := models.Inmueble{
		UserID:              agente.ID,
		CiudadID:            ciudad.ID,
		ReferenciaCatastral: "1111111AB2222C0001DE",
		Titulo:              "Ático luminoso centro Alicante",
		Tipo:                "atico",
		Operacion:           "venta",
		Precio:              240000,
		MetrosCuadrados:     96,
		Habitaciones:        3,
		Disponible:          true,
	}
	if err := model.Create(ctx, &piso); err != nil {
		t.Fatal(err)
	}

	perfil := models.Perfil{
		InmuebleID:            piso.ID,
		CertificadoEnergetico: "A",
		Orientacion:           "sureste",
		Garaje:                true,
		Ascensor:              true,
	}
	if err := model.Create(ctx, &perfil); err != nil {
		t.Fatal(err)
	}

	alquiler := models.Inmueble{
		UserID:              agente.ID,
		CiudadID:            ciudad.ID,
		ReferenciaCatastral: "2222222AB3333C0002FG",
		Titulo:              "Estudio alquiler playa",
		Tipo:                "piso",
		Operacion:           "alquiler",
		Precio:              850,
		MetrosCuadrados:     42,
		Habitaciones:        1,
		Disponible:          true,
	}
	if err := model.Create(ctx, &alquiler); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/inmuebles?operacion=venta&precio_max=250000").
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.titulo", "Ático luminoso centro Alicante").
		AssertJSONPath("0.ciudad.nombre", "Alicante").
		AssertJSONPath("0.perfil.certificado_energetico", "A")
}

func TestCrearInmuebleConBearerTokenValidaYEncolaJob(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	queued := queuetest.New(client)

	agente := client.Create(factories.User)
	tokenPlano := "dawmobiliaria-go-token-2026"
	hash := apitokens.HashToken(tokenPlano)
	agente.APIToken = &hash
	if err := model.Save(ctx, &agente); err != nil {
		t.Fatal(err)
	}

	prov := client.Create(factories.Provincia)
	ciudad := models.Ciudad{ProvinciaID: prov.ID, Nombre: "Elche", CodigoPostal: "03201"}
	if err := model.Create(ctx, &ciudad); err != nil {
		t.Fatal(err)
	}

	// Invitado recibe 401
	client.PostJSON("/api/inmuebles", map[string]any{"titulo": "Sin token"}).
		AssertUnauthorized()

	// Entrada inválida recibe 422
	client.WithToken(tokenPlano).PostJSON("/api/inmuebles", map[string]any{
		"ciudad_id":            ciudad.ID,
		"referencia_catastral": "INVALIDA",
		"titulo":               "No",
		"tipo":                 "castillo",
		"operacion":            "permuta",
		"precio":               -50,
		"metros_cuadrados":     5,
		"habitaciones":         1,
	}).AssertUnprocessable()

	// Alta válida con Bearer token real crea registro y encola SincronizarCatastro
	client.WithToken(tokenPlano).PostJSON("/api/inmuebles", map[string]any{
		"ciudad_id":            ciudad.ID,
		"referencia_catastral": "9872023vh5797s0001wx",
		"titulo":               "Dúplex reformado junto al palmeral",
		"descripcion":          "Incluye plaza de garaje",
		"tipo":                 "piso",
		"operacion":            "venta",
		"precio":               195000,
		"metros_cuadrados":     105,
		"habitaciones":         3,
	}).AssertCreated().
		AssertJSONPath("referencia_catastral", "9872023VH5797S0001WX")

	queued.AssertPushed(func(job queuetest.Job[jobs.SincronizarCatastro]) bool {
		return job.Job.ReferenciaCatastral == "9872023VH5797S0001WX"
	})
}

func TestPolicyImpideBorrarInmuebleAjenoPeroPermiteAdmin(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	dueno := client.Create(factories.User)
	intruso := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))

	tokenIntruso := "token-intruso-2026"
	hIntruso := apitokens.HashToken(tokenIntruso)
	intruso.APIToken = &hIntruso
	if err := model.Save(ctx, &intruso); err != nil {
		t.Fatal(err)
	}

	tokenAdmin := "token-admin-2026"
	hAdmin := apitokens.HashToken(tokenAdmin)
	admin.APIToken = &hAdmin
	if err := model.Save(ctx, &admin); err != nil {
		t.Fatal(err)
	}

	prov := client.Create(factories.Provincia)
	ciudad := models.Ciudad{ProvinciaID: prov.ID, Nombre: "Valencia", CodigoPostal: "46001"}
	if err := model.Create(ctx, &ciudad); err != nil {
		t.Fatal(err)
	}

	inmueble := models.Inmueble{
		UserID:              dueno.ID,
		CiudadID:            ciudad.ID,
		ReferenciaCatastral: "3333333AB4444C0003HI",
		Titulo:              "Chalet independiente en Rocafort",
		Tipo:                "chalet",
		Operacion:           "venta",
		Precio:              420000,
		MetrosCuadrados:     210,
		Habitaciones:        4,
		Disponible:          true,
	}
	if err := model.Create(ctx, &inmueble); err != nil {
		t.Fatal(err)
	}

	ruta := fmt.Sprintf("/api/inmuebles/%d", inmueble.ID)
	client.WithToken(tokenIntruso).DeleteJSON(ruta).AssertForbidden()
	client.WithToken(tokenAdmin).DeleteJSON(ruta).AssertNoContent()
}

func TestJobSincronizarCatastroConsumeAPIExternaFalsa(t *testing.T) {
	client := tests.New(t)
	httpFake := httpclienttest.New(client)
	httpFake.Respond("catastro.ejemplo.daw/api/v1/parcelas/*", httpclienttest.JSON(map[string]any{
		"verificado": true,
		"superficie": 105,
	}))

	client.Attempt(jobs.SincronizarCatastro{
		InmuebleID:          1,
		ReferenciaCatastral: "9872023VH5797S0001WX",
	}).AssertSucceeded()
}

func TestEndpointBIMercadoCalculaRankingPorCiudad(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	agente := client.Create(factories.User)
	provAlicante := models.Provincia{Nombre: "Alicante", CodigoINE: "03"}
	provMadrid := models.Provincia{Nombre: "Madrid", CodigoINE: "28"}
	if err := model.Create(ctx, &provAlicante); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &provMadrid); err != nil {
		t.Fatal(err)
	}

	alicante := models.Ciudad{ProvinciaID: provAlicante.ID, Nombre: "Alicante", CodigoPostal: "03001"}
	madrid := models.Ciudad{ProvinciaID: provMadrid.ID, Nombre: "Madrid", CodigoPostal: "28001"}
	if err := model.Create(ctx, &alicante); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &madrid); err != nil {
		t.Fatal(err)
	}

	i1 := models.Inmueble{UserID: agente.ID, CiudadID: alicante.ID, ReferenciaCatastral: "4444444AB5555C0004JK", Titulo: "Piso Alicante", Tipo: "piso", Operacion: "venta", Precio: 200000, MetrosCuadrados: 100, Habitaciones: 3, Disponible: true}
	i2 := models.Inmueble{UserID: agente.ID, CiudadID: madrid.ID, ReferenciaCatastral: "5555555AB6666C0005LM", Titulo: "Piso Salamanca", Tipo: "piso", Operacion: "venta", Precio: 500000, MetrosCuadrados: 100, Habitaciones: 3, Disponible: true}
	if err := model.Create(ctx, &i1); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &i2); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/bi/mercado").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONPath("0.ciudad", "Madrid").
		AssertJSONPath("0.ranking_precio", float64(1)).
		AssertJSONPath("1.ciudad", "Alicante").
		AssertJSONPath("1.ranking_precio", float64(2))
}
