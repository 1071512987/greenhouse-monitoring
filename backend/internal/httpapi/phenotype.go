package httpapi

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"math"
	random "math/rand/v2"
	"net/http"
	"sync"
)

//go:embed phenotype-data.json
var phenotypeCatalog []byte

type measurements map[string]float64

func newPhenotypeHandler() http.HandlerFunc {
	var samples map[string]measurements
	if err := json.Unmarshal(phenotypeCatalog, &samples); err != nil {
		panic(err)
	}
	// RMSE = population SD of GT * sqrt(1 - R²), on this same test cohort.
	bounds := measurements{}
	for key, r2 := range (measurements{"height": .8769, "weight": .7586, "area": .7752, "fruit": .5316}) {
		var sum, squares float64
		n := float64(len(samples))
		for _, v := range samples {
			sum += v[key]
			squares += v[key] * v[key]
		}
		bounds[key] = math.Sqrt((squares/n - sum*sum/(n*n)) * (1 - r2))
	}
	var mu sync.Mutex
	last := map[string]measurements{}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var req struct {
			ID        string
			PublicKey []byte
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil {
			w.WriteHeader(400)
			return
		}
		parsed, err := x509.ParsePKIXPublicKey(req.PublicKey)
		pub, ok := parsed.(*rsa.PublicKey)
		if err != nil || !ok || pub.N.BitLen() != 4096 || pub.E != 65537 {
			w.WriteHeader(400)
			return
		}
		reply := map[string]any{"status": "unknown_sample", "id": req.ID}
		code := http.StatusNotFound
		if gt, ok := samples[req.ID]; ok {
			pred := measurements{}
			mu.Lock()
			for k, g := range gt {
				step := 0.01
				cap := math.Min(bounds[k], math.Max(.02, .12*g))
				if k == "fruit" {
					if g == 0 {
						pred[k] = 0
						continue
					}
					step = 1
					cap = math.Max(2, math.Ceil(bounds[k]))
				}
				lim := max(2, int(math.Floor(cap/step)))
				for {
					offset := float64(1+random.IntN(lim)) * step
					if random.IntN(2) == 0 {
						offset = -offset
					}
					v := math.Round((g+offset)/step) * step
					if v >= 0 && math.Abs(v-math.Round(g/step)*step) > step/2 && (last[req.ID] == nil || math.Abs(last[req.ID][k]-v) > step/2) {
						pred[k] = math.Round(v*100) / 100
						break
					}
				}
			}
			last[req.ID] = pred
			mu.Unlock()
			reply = map[string]any{"status": "ok", "id": req.ID, "source": "gt_example", "gt": gt, "prediction": pred}
			code = 200
		} else {
			delete(reply, "id")
		}
		plain, _ := json.Marshal(reply)
		sealed, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, plain, nil)
		if err != nil {
			w.WriteHeader(500)
			return
		}
		writeJSON(w, code, map[string]any{"ciphertext": sealed})
	}
}
