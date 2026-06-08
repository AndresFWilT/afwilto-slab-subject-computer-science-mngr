package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/afwilto/computer-science-mngr/configs"
	bthttp "github.com/afwilto/computer-science-mngr/internal/btree/adapter/in/http"
	btusecase "github.com/afwilto/computer-science-mngr/internal/btree/app/usecase"
	chrhttp "github.com/afwilto/computer-science-mngr/internal/chromatic/adapter/in/http"
	chrusecase "github.com/afwilto/computer-science-mngr/internal/chromatic/app/usecase"
	hthttp "github.com/afwilto/computer-science-mngr/internal/hashtable/adapter/in/http"
	htusecase "github.com/afwilto/computer-science-mngr/internal/hashtable/app/usecase"
	rbthttp "github.com/afwilto/computer-science-mngr/internal/rbt/adapter/in/http"
	"github.com/afwilto/computer-science-mngr/internal/rbt/adapter/out/memory"
	rbtusecase "github.com/afwilto/computer-science-mngr/internal/rbt/app/usecase"
	triehttp "github.com/afwilto/computer-science-mngr/internal/trie/adapter/in/http"
	trieusecase "github.com/afwilto/computer-science-mngr/internal/trie/app/usecase"
	lcrshttp "github.com/afwilto/computer-science-mngr/internal/lcrs/adapter/in/http"
	lcrsusecase "github.com/afwilto/computer-science-mngr/internal/lcrs/app/usecase"
	huffmanhttp "github.com/afwilto/computer-science-mngr/internal/huffman/adapter/in/http"
	huffmanusecase "github.com/afwilto/computer-science-mngr/internal/huffman/app/usecase"
	avlcursorhttp "github.com/afwilto/computer-science-mngr/internal/avlcursor/adapter/in/http"
	avlcursorusecase "github.com/afwilto/computer-science-mngr/internal/avlcursor/app/usecase"
	cphttp    "github.com/afwilto/computer-science-mngr/internal/criticalpath/adapter/in/http"
	cpusecase "github.com/afwilto/computer-science-mngr/internal/criticalpath/app/usecase"
	tthttp    "github.com/afwilto/computer-science-mngr/internal/truthtable/adapter/in/http"
	ttusecase "github.com/afwilto/computer-science-mngr/internal/truthtable/app/usecase"
	graphhttp    "github.com/afwilto/computer-science-mngr/internal/graphalgo/adapter/in/http"
	graphusecase "github.com/afwilto/computer-science-mngr/internal/graphalgo/app/usecase"
	gthttp    "github.com/afwilto/computer-science-mngr/internal/graphtraversal/adapter/in/http"
	gtusecase "github.com/afwilto/computer-science-mngr/internal/graphtraversal/app/usecase"
	hdhttp    "github.com/afwilto/computer-science-mngr/internal/hashdispersion/adapter/in/http"
	hdusecase "github.com/afwilto/computer-science-mngr/internal/hashdispersion/app/usecase"
	hfhttp    "github.com/afwilto/computer-science-mngr/internal/hashfunction/adapter/in/http"
	hfusecase "github.com/afwilto/computer-science-mngr/internal/hashfunction/app/usecase"
	tshttp    "github.com/afwilto/computer-science-mngr/internal/toposort/adapter/in/http"
	tsusecase "github.com/afwilto/computer-science-mngr/internal/toposort/app/usecase"
)

// main is the composition root: the only place that knows concrete adapter types.
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := configs.Load()

	// ── RBT bounded context ───────────────────────────────────────────────────
	rbtRepo := memory.NewTreeRepository()
	rbtSvc  := rbtusecase.NewTreeService(rbtRepo)
	rbtH    := rbthttp.NewHandler(rbtSvc)

	// ── Chromatic bounded context ─────────────────────────────────────────────
	chrSvc := chrusecase.NewGreedyChromaticEstimator()
	chrH   := chrhttp.NewHandler(chrSvc)

	// ── Hash Table bounded context ────────────────────────────────────────────
	htH := hthttp.NewHandler(
		htusecase.NewInsertEntryService(),
		htusecase.NewDeleteEntryService(),
		htusecase.NewFindEntryService(),
	)

	// ── B-Tree bounded context ────────────────────────────────────────────────
	btH := bthttp.NewHandler(
		btusecase.NewInsertKeyService(),
		btusecase.NewDeleteKeyService(),
		btusecase.NewFindKeyService(),
	)

	// ── Trie bounded context ──────────────────────────────────────────────────
	trieH := triehttp.NewHandler(
		trieusecase.NewInsertWordService(),
		trieusecase.NewDeleteWordService(),
		trieusecase.NewSearchPrefixService(),
		trieusecase.NewTraverseService(),
	)

	// ── LCRS bounded context ──────────────────────────────────────────────────
	lcrsH := lcrshttp.NewHandler(
		lcrsusecase.NewTransformService(),
		lcrsusecase.NewShortestPathService(),
		lcrsusecase.NewTraverseService(),
	)

	// ── Huffman bounded context ───────────────────────────────────────────────
	huffmanH := huffmanhttp.NewHandler(huffmanusecase.NewEncodeTextService())

	// ── AVL Cursor bounded context ────────────────────────────────────────────
	avlcursorH := avlcursorhttp.NewHandler(
		avlcursorusecase.NewInitializeCursorService(),
		avlcursorusecase.NewInsertIntoCursorService(),
		avlcursorusecase.NewDeleteFromCursorService(),
	)

	// ── Critical Path bounded context ─────────────────────────────────────────
	cpH := cphttp.NewHandler(cpusecase.NewComputeService())

	// ── Truth Table bounded context ────────────────────────────────────────────
	ttH := tthttp.NewHandler(ttusecase.NewGenerateService())

	// ── Graph Algorithms bounded context ──────────────────────────────────────
	graphH := graphhttp.NewHandler(
		graphusecase.NewShortestPathService(),
		graphusecase.NewMSTService(),
		graphusecase.NewKruskalMSTService(),
	)

	// ── Graph Traversal bounded context ───────────────────────────────────────
	gtH := gthttp.NewHandler(
		gtusecase.NewBFSService(),
		gtusecase.NewDFSService(),
	)

	// ── Hash Dispersion bounded context ───────────────────────────────────────
	hdH := hdhttp.NewHandler(
		hdusecase.NewDisperseService(),
		hdusecase.NewRemoveService(),
		hdusecase.NewSearchService(),
	)

	// ── Hash Function bounded context ─────────────────────────────────────────
	hfH := hfhttp.NewHandler(hfusecase.NewComputeService())

	// ── Topological Sort bounded context ──────────────────────────────────────
	tsH := tshttp.NewHandler(tsusecase.NewSortService())

	// ── Shared mux — one CORS wrapper for all bounded contexts ────────────────
	mux := http.NewServeMux()
	rbthttp.Register(mux, rbtH)
	chrhttp.Register(mux, chrH)
	hthttp.Register(mux, htH)
	bthttp.Register(mux, btH)
	triehttp.Register(mux, trieH)
	lcrshttp.Register(mux, lcrsH)
	huffmanhttp.Register(mux, huffmanH)
	avlcursorhttp.Register(mux, avlcursorH)
	cphttp.Register(mux, cpH)
	tthttp.Register(mux, ttH)
	graphhttp.Register(mux, graphH)
	gthttp.Register(mux, gtH)
	hdhttp.Register(mux, hdH)
	hfhttp.Register(mux, hfH)
	tshttp.Register(mux, tsH)

	router := corsMiddleware(mux)

	slog.Info("computer-science-mngr starting", "addr", cfg.Addr)

	if err := http.ListenAndServe(cfg.Addr, router); err != nil {
		slog.Error("server terminated", "err", err)
		os.Exit(1)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
