package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"fraun-diff/internal/diffract"
	"fraun-diff/internal/model"
	"fraun-diff/internal/rect"
	"fraun-diff/internal/young"
)

const maxBodyBytes = 1 << 20

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	OK      bool   `json:"ok"`
	Service string `json:"service"`
}

type PatternResponse struct {
	Kind       string  `json:"kind"`
	Size       float64 `json:"size"`
	Wavelength float64 `json:"wavelength"`
	ZeroTheta  float64 `json:"zero_theta"`
	ZeroSin    float64 `json:"zero_sin"`
	LineY      float64 `json:"line_y"`
	I0         float64 `json:"i0"`
}

func New(staticDir, examplePath string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/example", makeExampleHandler(examplePath))
	mux.HandleFunc("/api/pattern", handlePattern)
	mux.HandleFunc("/api/young", handleYoung)
	mux.HandleFunc("/api/rect", handleRect)
	mux.Handle("/", fileServer(staticDir))
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	writeJSON(w, http.StatusOK, HealthResponse{OK: true, Service: "fraun-diff"})
}

func handlePattern(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := model.Parse(data)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := patternOf(c)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

type YoungRequest struct {
	Wavelength float64 `json:"wavelength"`
	A          float64 `json:"a"`
	D          float64 `json:"d"`
	Screen     float64 `json:"screen_distance"`
}

func handleYoung(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req YoungRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := young.New(req.Wavelength, req.A, req.D, req.Screen)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	dark, err := p.FirstDark()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	space, err := p.FringeSpacing()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{
		"i0":             p.Intensity(0),
		"first_dark":     dark,
		"fringe_spacing": space,
		"i_dark":         p.Intensity(dark),
	})
}

type RectRequest struct {
	Wavelength float64 `json:"wavelength"`
	Ax         float64 `json:"ax"`
	Ay         float64 `json:"ay"`
	Screen     float64 `json:"screen_distance"`
}

func handleRect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req RectRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := rect.New(req.Wavelength, req.Ax, req.Ay, req.Screen)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	zx, err := p.ZeroX()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	zy, err := p.ZeroY()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{
		"i0":     p.Intensity(0, 0),
		"zero_x": zx,
		"zero_y": zy,
		"aspect": p.Aspect(),
	})
}

func patternOf(c model.Case) (PatternResponse, error) {
	var acc map[string]float64
	switch s := c.(type) {
	case *model.Slit:
		p, err := diffract.NewSlitPattern(s.Wavelength, s.A, s.ScreenDistance)
		if err != nil {
			return PatternResponse{}, err
		}
		z := p.FirstZero()
		if !z.OK {
			return PatternResponse{}, fmt.Errorf("no real first zero")
		}
		acc["zero_theta"] = z.Theta
		acc["zero_sin"] = z.SinTheta
		acc["line_y"] = z.LineY
		acc["i0"] = p.Intensity(0)
		return PatternResponse{
			Kind: string(c.Kind()), Size: s.A, Wavelength: s.Wavelength,
			ZeroTheta: acc["zero_theta"], ZeroSin: acc["zero_sin"], LineY: acc["line_y"], I0: acc["i0"],
		}, nil
	case *model.Aperture:
		p, err := diffract.NewAiryPattern(s.Wavelength, s.Diameter, s.ScreenDistance)
		if err != nil {
			return PatternResponse{}, err
		}
		z := p.FirstDarkRing()
		if !z.OK {
			return PatternResponse{}, fmt.Errorf("no real first dark ring")
		}
		return PatternResponse{
			Kind: string(c.Kind()), Size: s.Diameter, Wavelength: s.Wavelength,
			ZeroTheta: z.Theta, ZeroSin: z.SinTheta, LineY: z.LineY, I0: p.Intensity(0),
		}, nil
	default:
		return PatternResponse{}, fmt.Errorf("unsupported kind")
	}
}

func makeExampleHandler(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "GET required")
			return
		}
		f, err := os.Open(path)
		if err != nil {
			writeError(w, http.StatusNotFound, "example unavailable: "+err.Error())
			return
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return fmt.Errorf("request body is not valid JSON: %v", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

func fileServer(dir string) http.Handler {
	inner := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		inner.ServeHTTP(w, r)
	})
}
