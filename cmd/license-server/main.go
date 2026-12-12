// Command license-server runs the TNotes Enterprise License Admin Dashboard and
// REST API backed by PostgreSQL, issuing offline-verifiable Ed25519 license files.
package main

import (
	"context"
	"crypto/ed25519"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/fmilleschitz/TNotes/internal/license"
	"github.com/fmilleschitz/TNotes/internal/licenseportal"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "keygen" {
		runKeygen()
		return
	}

	listenAddr := flag.String("listen", os.Getenv("LISTEN_ADDR"), "HTTP listen address (default 127.0.0.1:8090 in --memory mode, :8090 in production)")
	databaseURL := flag.String("db", os.Getenv("DATABASE_URL"), "PostgreSQL connection DSN (postgres://...)")
	adminToken := flag.String("admin-token", os.Getenv("ADMIN_TOKEN"), "Bearer token protecting /api/* admin routes (required in PostgreSQL mode)")
	privKeyB64 := flag.String("private-key", os.Getenv("LICENSE_PRIVATE_KEY"), "Base64 Ed25519 private key for signing licenses (required in PostgreSQL mode)")
	useMemory := flag.Bool("memory", false, "Use in-memory store instead of PostgreSQL (dev/demo only)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := strings.TrimSpace(*listenAddr)
	token := strings.TrimSpace(*adminToken)
	keyB64 := strings.TrimSpace(*privKeyB64)

	if !*useMemory {
		if token == "" {
			log.Fatal("ADMIN_TOKEN (or -admin-token) is required in PostgreSQL production mode")
		}
		if keyB64 == "" {
			log.Fatal("LICENSE_PRIVATE_KEY (or -private-key) is required in PostgreSQL production mode (run `license-server keygen`)")
		}
		if addr == "" {
			addr = ":8090"
		}
	} else {
		if addr == "" {
			addr = "127.0.0.1:8090"
		}
		if token == "" {
			log.Println("WARNING: ADMIN_TOKEN is not set in --memory dev mode; /api/* endpoints are unauthenticated on " + addr)
		}
	}

	privKey := resolveSigningKey(keyB64)

	var (
		store licenseportal.Store
		err   error
	)
	if *useMemory {
		log.Println("WARNING: running with in-memory store (--memory); data will not persist across restarts.")
		store = licenseportal.NewMemoryStore()
	} else {
		store, err = licenseportal.NewPostgresStore(ctx, *databaseURL)
		if err != nil {
			log.Fatalf("PostgreSQL connection failed: %v (set DATABASE_URL or pass --memory for local demo)", err)
		}
	}
	defer func() { _ = store.Close() }()

	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}

	handler, err := licenseportal.NewServer(store, privKey, token)
	if err != nil {
		log.Fatalf("create license server: %v", err)
	}

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("TNotes Enterprise License Portal listening on http://%s", displayAddr(addr))
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}

func resolveSigningKey(privKeyB64 string) ed25519.PrivateKey {
	if privKeyB64 != "" {
		priv, err := license.DecodePrivateKey(privKeyB64)
		if err != nil {
			log.Fatalf("invalid LICENSE_PRIVATE_KEY: %v", err)
		}
		return priv
	}
	pub, priv, err := license.GenerateKeyPair()
	if err != nil {
		log.Fatalf("generate ephemeral keypair: %v", err)
	}
	log.Printf("WARNING: LICENSE_PRIVATE_KEY not set — generated ephemeral Ed25519 key pair.")
	log.Printf("Public Key (set TNOTES_LICENSE_PUBLIC_KEY for testing): %s", license.EncodePublicKey(pub))
	return priv
}

func runKeygen() {
	pub, priv, err := license.GenerateKeyPair()
	if err != nil {
		log.Fatalf("keygen failed: %v", err)
	}
	pubB64 := license.EncodePublicKey(pub)
	privB64 := license.EncodePrivateKey(priv)
	fmt.Println("# Keep LICENSE_PRIVATE_KEY secret on your license-server host:")
	fmt.Printf("export LICENSE_PRIVATE_KEY=%q\n\n", privB64)
	fmt.Println("# Embed the public key into production TNotes desktop builds:")
	fmt.Printf("wails build -clean -platform windows/amd64 -nsis -ldflags \"-X github.com/fmilleschitz/TNotes/internal/license.DefaultPublicKeyBase64=%s\"\n", pubB64)
}

func displayAddr(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "localhost" + addr
	}
	return addr
}
