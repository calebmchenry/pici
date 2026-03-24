package server

import (
	"fmt"
	"io/fs"
	"net/http"

	"github.com/calebmchenry/pici/web"
)

func Handler() (http.Handler, error) {
	distFS, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		return nil, fmt.Errorf("failed to access embedded dist assets: %w", err)
	}

	return http.FileServer(http.FS(distFS)), nil
}

func Start(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid port %d", port)
	}

	h, err := Handler()
	if err != nil {
		return err
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	server := &http.Server{
		Addr:    addr,
		Handler: h,
	}

	return server.ListenAndServe()
}
