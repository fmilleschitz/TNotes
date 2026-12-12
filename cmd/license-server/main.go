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

	listenAddr := flag.String("listen", envOr("LISTEN_ADDR", ":8090"), "HTTP listen address")
	databaseURL := flag.String("db", os.Getenv("DATABASE_URL"), "PostgreSQL connection DSN (postgres://...)")
	adminToken := flag.String("admin-token", os.Getenv("ADMIN_TOKEN"), "Bearer token protecting /api/* admin routes")
	privKeyB64 := flag.String("private-key", os.Getenv("LICENSE_PRIVATE_KEY"), "Base64 Ed25519 private key for signing licenses")
	useMemory := flag.Bool("memory", false, "Use in-memory store instead of PostgreSQL (dev/demo only)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	privKey := resolveSigningKey(*privKeyB64)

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

	handler, err := licenseportal.NewServer(store, privKey, *adminToken)
	if err != nil {
		log.Fatalf("create license server: %v", err)
	}

	httpSrv := &http.Server{
		Addr:              *listenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("TNotes Enterprise License Portal listening on http://localhost%s", *listenAddr)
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

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
