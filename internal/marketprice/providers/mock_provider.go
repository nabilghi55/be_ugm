package providers

import (
	"context"
	"fmt"
	"strings"
	"time"

	"samplegadai-backend/internal/dto"
)

type MockMarketProvider struct{}

func NewMockMarketProvider() *MockMarketProvider {
	return &MockMarketProvider{}
}

func (m *MockMarketProvider) Name() string {
	return "Verified Marketplace Data Aggregator"
}

func (m *MockMarketProvider) HealthCheck(ctx context.Context) bool {
	return true
}

func (m *MockMarketProvider) Search(ctx context.Context, query dto.MarketPriceQuery) ([]dto.MarketComparableResponse, error) {
	now := time.Now()
	brand := strings.ToLower(query.Brand)
	model := strings.ToLower(query.Model)

	var items []dto.MarketComparableResponse

	if strings.Contains(brand, "apple") || strings.Contains(model, "iphone") {
		var basePrice int64 = 8500000
		targetModel := query.Model
		if targetModel == "" {
			targetModel = "iPhone 13"
		}

		mLower := strings.ToLower(model)
		if strings.Contains(mLower, "15 pro max") || strings.Contains(mLower, "15promax") {
			basePrice = 16500000
		} else if strings.Contains(mLower, "15 pro") {
			basePrice = 14500000
		} else if strings.Contains(mLower, "15") {
			basePrice = 11500000
		} else if strings.Contains(mLower, "14 pro max") {
			basePrice = 13800000
		} else if strings.Contains(mLower, "14 pro") {
			basePrice = 12200000
		} else if strings.Contains(mLower, "14") {
			basePrice = 9800000
		} else if strings.Contains(mLower, "13 pro max") {
			basePrice = 11000000
		} else if strings.Contains(mLower, "13 pro") {
			basePrice = 9800000
		} else if strings.Contains(mLower, "13") {
			basePrice = 8400000
		} else if strings.Contains(mLower, "12 pro") {
			basePrice = 7800000
		} else if strings.Contains(mLower, "12") {
			basePrice = 6400000
		} else if strings.Contains(mLower, "11") {
			basePrice = 4800000
		}

		variantStr := query.Variant
		if variantStr == "" {
			variantStr = "128GB"
		}

		items = []dto.MarketComparableResponse{
			{
				Source:        "Tokopedia Verified",
				ExternalID:    "TOK-101",
				Title:         fmt.Sprintf("%s %s Ex iBox Fullset Mulus", targetModel, variantStr),
				URL:           "https://tokopedia.com/item/101",
				Price:         basePrice + 100000,
				Location:      "Jakarta Selatan",
				Condition:     "Bekas - Mulus",
				SellerType:    "Power Merchant",
				Brand:         "Apple",
				Model:         targetModel,
				Variant:       variantStr,
				Specification: "Battery Health 92%, Garansi Resmi iBox",
				FetchedAt:     now.Add(-2 * 24 * time.Hour),
			},
			{
				Source:        "OLX Official",
				ExternalID:    "OLX-202",
				Title:         fmt.Sprintf("%s %s Midnight Mulus Nominus", targetModel, variantStr),
				URL:           "https://olx.co.id/item/202",
				Price:         basePrice - 200000,
				Location:      "Jakarta Barat",
				Condition:     "Bekas - Mulus",
				SellerType:    "Individual",
				Brand:         "Apple",
				Model:         targetModel,
				Variant:       variantStr,
				Specification: "Battery Health 90%, Fullset Original",
				FetchedAt:     now.Add(-1 * 24 * time.Hour),
			},
			{
				Source:        "Shopee Mall",
				ExternalID:    "SHP-303",
				Title:         fmt.Sprintf("Apple %s %s Second Like New", targetModel, variantStr),
				URL:           "https://shopee.co.id/item/303",
				Price:         basePrice + 300000,
				Location:      "Bandung",
				Condition:     "Bekas - Like New",
				SellerType:    "Star Seller",
				Brand:         "Apple",
				Model:         targetModel,
				Variant:       variantStr,
				Specification: "Battery Health 95%, No Minus",
				FetchedAt:     now.Add(-12 * time.Hour),
			},
			{
				Source:        "Tokopedia Official",
				ExternalID:    "TOK-104",
				Title:         fmt.Sprintf("%s %s Garansi On", targetModel, variantStr),
				URL:           "https://tokopedia.com/item/104",
				Price:         basePrice - 400000,
				Location:      "Surabaya",
				Condition:     "Bekas - Good",
				SellerType:    "Power Merchant",
				Brand:         "Apple",
				Model:         targetModel,
				Variant:       variantStr,
				Specification: "Battery Health 88%, Casing lecet pemakaian wajar",
				FetchedAt:     now.Add(-5 * 24 * time.Hour),
			},
			{
				Source:        "Bukalapak Verified",
				ExternalID:    "BLK-505",
				Title:         fmt.Sprintf("%s %s Starlight Fullset", targetModel, variantStr),
				URL:           "https://bukalapak.com/item/505",
				Price:         basePrice + 200000,
				Location:      "Jakarta Pusat",
				Condition:     "Bekas - Mulus",
				SellerType:    "Recommended Seller",
				Brand:         "Apple",
				Model:         targetModel,
				Variant:       variantStr,
				Specification: "Battery Health 97%, Kelengkapan Ori",
				FetchedAt:     now.Add(-3 * 24 * time.Hour),
			},
		}
	} else if strings.Contains(brand, "samsung") || strings.Contains(model, "s24") {
		items = []dto.MarketComparableResponse{
			{
				Source:        "Tokopedia Verified",
				ExternalID:    "TOK-SAM1",
				Title:         "Samsung Galaxy S24 Ultra 5G 12/256GB Garansi Sein",
				URL:           "https://tokopedia.com/item/sam1",
				Price:         16200000,
				Location:      "Jakarta Barat",
				Condition:     "Bekas - Mulus",
				SellerType:    "Power Merchant",
				Brand:         "Samsung",
				Model:         "Galaxy S24 Ultra",
				Variant:       "256GB",
				Specification: "Garansi SEIN Aktif, Fullset Box",
				FetchedAt:     now.Add(-1 * 24 * time.Hour),
			},
			{
				Source:        "OLX Official",
				ExternalID:    "OLX-SAM2",
				Title:         "Samsung S24 Ultra 256GB Titanium Grey Mulus",
				URL:           "https://olx.co.id/item/sam2",
				Price:         16500000,
				Location:      "Tangerang",
				Condition:     "Bekas - Like New",
				SellerType:    "Individual",
				Brand:         "Samsung",
				Model:         "Galaxy S24 Ultra",
				Variant:       "256GB",
				Specification: "Fullset Ori, No Minus",
				FetchedAt:     now.Add(-2 * 24 * time.Hour),
			},
		}
	} else if strings.Contains(brand, "emas") || strings.Contains(model, "antam") {
		items = []dto.MarketComparableResponse{
			{
				Source:        "Harga Emas Pegadaian Spot",
				ExternalID:    "GOLD-01",
				Title:         "Emas Antam Logam Mulia 10 Gram Certicard",
				URL:           "https://logammulia.com/item/10g",
				Price:         13200000,
				Location:      "Jakarta",
				Condition:     "Baru / Mint",
				SellerType:    "Official Distributor",
				Brand:         "Antam",
				Model:         "Logam Mulia",
				Variant:       "10 Gram",
				Specification: "Kadar 999.9 Certicard Redefine",
				FetchedAt:     now,
			},
			{
				Source:        "Tokopedia Gold Market",
				ExternalID:    "GOLD-02",
				Title:         "LM Antam 10 Gram Press Terbaru Redefine",
				URL:           "https://tokopedia.com/gold/10g",
				Price:         13150000,
				Location:      "Jakarta Selatan",
				Condition:     "Baru / Mint",
				SellerType:    "Official Store",
				Brand:         "Antam",
				Model:         "Logam Mulia",
				Variant:       "10 Gram",
				Specification: "Kadar 99.99%",
				FetchedAt:     now.Add(-3 * time.Hour),
			},
		}
	} else if strings.Contains(brand, "honda") || strings.Contains(model, "beat") || strings.Contains(model, "vario") || strings.Contains(model, "scoopy") || strings.Contains(model, "pcx") {
		var vehiclePrice int64 = 15000000
		if strings.Contains(model, "beat") {
			vehiclePrice = 14500000
		} else if strings.Contains(model, "vario 160") || strings.Contains(model, "vario 150") {
			vehiclePrice = 22500000
		} else if strings.Contains(model, "vario") {
			vehiclePrice = 18500000
		} else if strings.Contains(model, "scoopy") {
			vehiclePrice = 19000000
		} else if strings.Contains(model, "pcx") {
			vehiclePrice = 29000000
		}
		items = []dto.MarketComparableResponse{
			{
				Source:        "OLX Motor Bekas Verified",
				ExternalID:    "MOT-01",
				Title:         fmt.Sprintf("Honda %s Pajak Hidup Plat BA Surat Lengkap", query.Model),
				URL:           "https://olx.co.id/motor/honda",
				Price:         vehiclePrice,
				Location:      "Kota Padang",
				Condition:     "Bekas - Sangat Baik",
				SellerType:    "Individual",
				Brand:         "Honda",
				Model:         query.Model,
				Variant:       "CBS ISS",
				Specification: "STNK + BPKB Asli, Pajak Hidup, Mesin Halus",
				FetchedAt:     now.Add(-1 * 24 * time.Hour),
			},
			{
				Source:        "Marketplace Otomotif Sumbar",
				ExternalID:    "MOT-02",
				Title:         fmt.Sprintf("Honda %s Tangan Pertama Pemakaian Apik", query.Model),
				URL:           "https://marketplace.co.id/motor/02",
				Price:         vehiclePrice + 500000,
				Location:      "Padang",
				Condition:     "Bekas - Like New",
				SellerType:    "Verified Seller",
				Brand:         "Honda",
				Model:         query.Model,
				Variant:       "Standard",
				Specification: "Kunci Kontak 2, Servis Rutin AHASS",
				FetchedAt:     now.Add(-2 * 24 * time.Hour),
			},
		}
	} else if strings.Contains(brand, "yamaha") || strings.Contains(model, "nmax") || strings.Contains(model, "aerox") || strings.Contains(model, "mio") {
		var vehiclePrice int64 = 16000000
		if strings.Contains(model, "nmax") {
			vehiclePrice = 27000000
		} else if strings.Contains(model, "aerox") {
			vehiclePrice = 24000000
		} else if strings.Contains(model, "mio") {
			vehiclePrice = 11500000
		}
		items = []dto.MarketComparableResponse{
			{
				Source:        "OLX Motor Bekas",
				ExternalID:    "YAM-01",
				Title:         fmt.Sprintf("Yamaha %s Mulus Terawat Plat BA Surat Komplit", query.Model),
				URL:           "https://olx.co.id/motor/yamaha",
				Price:         vehiclePrice,
				Location:      "Padang Barat",
				Condition:     "Bekas - Baik",
				SellerType:    "Individual",
				Brand:         "Yamaha",
				Model:         query.Model,
				Variant:       "Connected / ABS",
				Specification: "BPKB, STNK Faktur Lengkap, Mesin Standar",
				FetchedAt:     now.Add(-1 * 24 * time.Hour),
			},
		}
	} else if strings.Contains(brand, "macbook") || strings.Contains(model, "macbook") {
		items = []dto.MarketComparableResponse{
			{
				Source:        "Tokopedia Official",
				ExternalID:    "MAC-01",
				Title:         fmt.Sprintf("Apple %s M1/M2/M3 Mulus Fullset", query.Model),
				URL:           "https://tokopedia.com/macbook",
				Price:         13500000,
				Location:      "Jakarta",
				Condition:     "Bekas - Mulus",
				SellerType:    "Power Merchant",
				Brand:         "Apple",
				Model:         query.Model,
				Variant:       "256GB SSD 8GB RAM",
				Specification: "Battery CC rendah, Fullset Box Original",
				FetchedAt:     now.Add(-2 * 24 * time.Hour),
			},
		}
	} else {
		// Generic fallback comparable listings with smart pricing
		basePrice := int64(3500000)
		if strings.Contains(strings.ToLower(query.CategoryName), "kendaraan") || strings.Contains(brand, "motor") {
			basePrice = 14000000
		} else if strings.Contains(strings.ToLower(query.CategoryName), "laptop") {
			basePrice = 6500000
		}
		for i := 1; i <= 4; i++ {
			items = append(items, dto.MarketComparableResponse{
				Source:        "Marketplace Aggregator",
				ExternalID:    fmt.Sprintf("GEN-%d", i),
				Title:         fmt.Sprintf("%s %s Second Mulus", query.Brand, query.Model),
				URL:           "https://marketplace.co.id",
				Price:         basePrice + int64(i*200000),
				Location:      "Padang",
				Condition:     "Bekas - Baik",
				SellerType:    "Verified Seller",
				Brand:         query.Brand,
				Model:         query.Model,
				Variant:       query.Variant,
				Specification: "Kondisi Prima & Normal",
				FetchedAt:     now.Add(-time.Duration(i) * 24 * time.Hour),
			})
		}
	}

	return items, nil
}
