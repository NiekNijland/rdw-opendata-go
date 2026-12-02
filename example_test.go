package rdw_test

import (
	"context"
	"fmt"

	rdw "github.com/NiekNijland/rdw-opendata-go"
	"github.com/NiekNijland/rdw-opendata-go/rdwtest"
)

func ExampleQueryBuilder_WhereAny() {
	client, err := rdw.New()
	if err != nil {
		fmt.Println(err)

		return
	}

	params, err := client.RegisteredVehicles().
		WhereAny(func(q *rdw.RegisteredVehicleQuery) *rdw.RegisteredVehicleQuery {
			return q.WhereStartsWith(rdw.RegisteredVehicleFieldCommercialName, "GTI").
				WhereContains(rdw.RegisteredVehicleFieldCommercialName, "R32")
		}).
		ToSoQLParams()
	if err != nil {
		fmt.Println(err)

		return
	}

	where, _ := params.Get("$where")
	fmt.Println(where)

	// Output:
	// (starts_with(handelsbenaming, 'GTI')) OR (contains(handelsbenaming, 'R32'))
}

func ExampleQueryBuilder_ToSoQLParams() {
	client, err := rdw.New()
	if err != nil {
		fmt.Println(err)

		return
	}

	params, err := client.RegisteredVehicles().
		WhereEq(rdw.RegisteredVehicleFieldCanBeTransferred, true).
		WhereEq(rdw.RegisteredVehicleFieldHasOpenRecall, false).
		ToSoQLParams()
	if err != nil {
		fmt.Println(err)

		return
	}

	where, _ := params.Get("$where")
	fmt.Println(where)

	// Output:
	// (tenaamstellen_mogelijk = 'Ja') AND (openstaande_terugroepactie_indicator = 'Nee')
}

func ExampleNew() {
	client, err := rdw.New(
		rdw.WithAppToken("YOUR_SOCRATA_APP_TOKEN"),
		rdw.WithUserAgent("your-app/1.0"),
		rdw.WithMaxRetries(2),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(client.Config().UserAgent, client.Config().MaxRetries)

	// Output:
	// your-app/1.0 2
}

func ExampleSchemaRegistry() {
	schema := rdw.NewSchemaRegistry().Get(rdw.DatasetRegisteredVehicles)

	for _, field := range schema.FieldsWithVocabulary() {
		fmt.Println(field.Variant, field.Vocabulary.Exhaustive)
	}

	// Output:
	// VehicleType true
	// Brand false
	// CommercialName false
	// PrimaryColor true
	// SecondaryColor true
}

func ExampleRelations() {
	fake := rdwtest.NewFakeRdw().
		WithRegisteredVehicles(rdw.Row{"kenteken": "6ZNS30"}).
		WithRegisteredVehicleFuels(rdw.Row{"kenteken": "6ZNS30", "brandstof_omschrijving": "Benzine"})

	ctx := context.Background()

	vehicle, _, err := fake.RegisteredVehicles().First(ctx)
	if err != nil {
		fmt.Println(err)

		return
	}

	query, err := fake.Relations().FuelsFor(vehicle)
	if err != nil {
		fmt.Println(err)

		return
	}

	fuels, err := query.Get(ctx)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(len(fuels), *fuels[0].FuelDescription)

	// Output:
	// 1 Benzine
}
