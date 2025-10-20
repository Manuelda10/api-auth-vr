package main

import (
	"api-auth/internal/config"
	httpinfra "api-auth/internal/infrastructure/http"
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/go-chi/chi/v5"
)

func main() {
	cfg := config.Load()

	r := chi.NewRouter()
	api := httpinfra.BuildRouter(context.Background(), cfg)
	r.Mount("/v1", api)

	// Lambda vs local
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		log.Println("Running in AWS Lambda mode (custom API Gateway v2 adapter)")
		lambda.Start(func(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
			return serveHTTPViaAdapter(ctx, r, req)
		})
		return
	}

	addr := ":" + cfg.HTTPPort
	log.Printf("Local server listening on %s\n", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

// serveHTTPViaAdapter bridges API Gateway v2 <-> net/http without external proxies.
func serveHTTPViaAdapter(ctx context.Context, h http.Handler, ev events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	// Método HTTP: v2 -> RequestContext.HTTP.Method
	method := ev.RequestContext.HTTP.Method
	if method == "" {
		// fallback: algunos eventos traen RouteKey con "GET /path"
		if rk := ev.RequestContext.RouteKey; rk != "" {
			if i := strings.IndexByte(rk, ' '); i > 0 {
				method = rk[:i]
			}
		}
	}
	if method == "" {
		method = "GET"
	}

	rawPath := ev.RawPath
	if rawPath == "" {
		rawPath = ev.RequestContext.HTTP.Path
		if rawPath == "" {
			rawPath = "/"
		}
	}

	host := ev.Headers["host"]
	u := &url.URL{
		Scheme:   "https",
		Host:     host,
		Path:     rawPath,
		RawQuery: ev.RawQueryString,
	}

	// Body
	var body io.Reader
	if ev.Body != "" {
		var b []byte
		if ev.IsBase64Encoded {
			decoded, err := base64.StdEncoding.DecodeString(ev.Body)
			if err != nil {
				return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusBadRequest, Body: "invalid base64 body"}, nil
			}
			b = decoded
		} else {
			b = []byte(ev.Body)
		}
		body = bytes.NewReader(b)
	}

	req, _ := http.NewRequestWithContext(ctx, method, u.String(), body)

	// Headers (API GW v2 usa keys normalizadas; http.Header se encarga del casing)
	for k, v := range ev.Headers {
		req.Header.Set(k, v)
	}
	// Cookies
	for _, c := range ev.Cookies {
		req.Header.Add("Cookie", c)
	}

	// RemoteAddr desde source IP si existe
	if ip := ev.RequestContext.HTTP.SourceIP; ip != "" {
		req.RemoteAddr = net.JoinHostPort(ip, "0")
	}

	// Serve
	rec := newResponseRecorder()
	h.ServeHTTP(rec, req)

	// Response: copiar headers y cookies
	resp := events.APIGatewayV2HTTPResponse{
		StatusCode:      rec.status,
		Headers:         map[string]string{},
		Body:            "",
		IsBase64Encoded: false,
		Cookies:         nil,
	}

	// Extraer Cookies y headers normales
	for k, vals := range rec.header {
		if strings.EqualFold(k, "Set-Cookie") {
			for _, v := range vals {
				resp.Cookies = append(resp.Cookies, v)
			}
			continue
		}
		if len(vals) > 0 {
			// API GW v2 usa map[string]string: tomamos el primer valor.
			resp.Headers[k] = vals[0]
		}
	}

	// Body: decidir si enviar como texto o base64 (para binarios)
	bodyBytes := rec.body.Bytes()

	// Heurística binaria por Content-Type
	ct := resp.Headers["Content-Type"]
	if ct == "" {
		ct = resp.Headers["content-type"]
	}
	mediaType, _, _ := mime.ParseMediaType(ct)
	isBinary := false
	switch {
	case strings.HasPrefix(mediaType, "image/"),
		strings.HasPrefix(mediaType, "audio/"),
		strings.HasPrefix(mediaType, "video/"),
		mediaType == "application/octet-stream",
		mediaType == "application/pdf",
		strings.HasSuffix(mediaType, "+protobuf"),
		strings.HasSuffix(mediaType, "+avro"):
		isBinary = true
	}

	if isBinary {
		resp.Body = base64.StdEncoding.EncodeToString(bodyBytes)
		resp.IsBase64Encoded = true
	} else {
		resp.Body = rec.body.String()
	}

	return resp, nil
}

// responseRecorder implements http.ResponseWriter to capture headers/body/status.
type responseRecorder struct {
	header http.Header
	body   *bytes.Buffer
	status int
}

func newResponseRecorder() *responseRecorder {
	return &responseRecorder{
		header: make(http.Header),
		body:   &bytes.Buffer{},
		status: http.StatusOK,
	}
}

func (r *responseRecorder) Header() http.Header { return r.header }
func (r *responseRecorder) Write(b []byte) (int, error) {
	return r.body.Write(b)
}
func (r *responseRecorder) WriteHeader(code int) { r.status = code }
