package routes

import (
	"goitech/config"
	"goitech/limiter"
	"goitech/middleware"
	"goitech/static"
	authc "goitech/vicon/backend/auth"
	dashboardc "goitech/vicon/backend/dashboard"
	kategoric "goitech/vicon/backend/kategori"
	"goitech/vicon/backend/layanan"
	section_heroc "goitech/vicon/backend/master/section_hero"
	pesanc "goitech/vicon/backend/pesan"
	"goitech/vicon/backend/profil"
	"goitech/vicon/backend/project"
	"goitech/vicon/backend/testimoni"
	"goitech/vicon/backend/tim"
	homec "goitech/vicon/frontend/home"
	"goitech/vicon/visitor"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes() *httprouter.Router {
	router := httprouter.New()

	router.Handler("GET", "/assets/*filepath", static.Static())
	router.Handler("GET", "/template/*filepath", static.StaticBackend())
	router.ServeFiles("/storage/*filepath", http.Dir("storage"))

	router.GET("/login", authc.LoginPage)
	router.GET("/logout", authc.Logout)
	loginTB := limiter.NewTokenBucketLimiter(config.Redis, limiter.TokenBucketConfig{Capacity: 5, RefillRate: 1, Prefix: "rl", TTL: 30 * time.Minute})
	router.Handle("POST", "/login_post", middleware.Adapt(authc.LoginProcess, middleware.RateLimit(middleware.RateLimitOptions{Limiter: loginTB, Key: middleware.KeyByIP(), PolicyName: "token-bucket; cap=5; refill=1/s", Limit: 5})))
	router.GET("/", homec.HomePage)

	router.GET("/layanan/:slug", homec.DetailLayanan)
	router.GET("/project/:slug", homec.DetailProject)
	router.GET("/kategori_publik/:kategori", homec.KategoriProject)
	router.GET("/tentang_kami", homec.TentangPage)

	sectionHeroTB := limiter.NewTokenBucketLimiter(
		config.Redis,
		limiter.TokenBucketConfig{Capacity: 30, RefillRate: 1, Prefix: "rl:section_hero", TTL: 2 * time.Hour},
	)

	router.Handle("GET", "/section_hero_publik",
		middleware.Adapt(
			section_heroc.ApiSectionHero,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=30; refill=1/s",
				Limit:      30,
			}),
		),
	)
	router.Handle("GET", "/project_publik",
		middleware.Adapt(
			project.ApiProject,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=30; refill=1/s",
				Limit:      30,
			}),
		),
	)
	router.Handle("GET", "/layanan_publik",
		middleware.Adapt(
			layanan.ApiLayanan,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=30; refill=1/s",
				Limit:      30,
			}),
		),
	)
	router.Handle("GET", "/project_baru",
		middleware.Adapt(
			homec.ApiPojectBaru,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=30; refill=1/s",
				Limit:      30,
			}),
		),
	)
	router.Handle("GET", "/kategori_publik",
		middleware.Adapt(
			kategoric.ApiKategori,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=30; refill=1/s",
				Limit:      30,
			}),
		),
	)
	router.Handle("GET", "/mitra",
		middleware.Adapt(
			testimoni.ApiTestimoni,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=30; refill=1/s",
				Limit:      30,
			}),
		),
	)
	router.Handle("GET", "/tim_publik",
		middleware.Adapt(
			tim.ApiTim,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=30; refill=1/s",
				Limit:      30,
			}),
		),
	)
	router.Handle("GET", "/profil_publik",
		middleware.Adapt(
			profil.ApiProfil,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=30; refill=1/s",
				Limit:      30,
			}),
		),
	)
	router.Handle("GET", "/klien",
		middleware.Adapt(
			pesanc.ApiPesan,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=30; refill=1/s",
				Limit:      30,
			}),
		),
	)

	router.Handle("GET", "/detect",
		middleware.Adapt(
			visitor.DetectVisitorRoute,
			middleware.RateLimit(middleware.RateLimitOptions{
				Limiter:    sectionHeroTB,
				Key:        middleware.KeyByIPPath(),
				PolicyName: "token-bucket; cap=10; refill=1/s",
				Limit:      10,
			}),
		),
	)

	authenticated := []struct {
		method string
		path   string
		handle httprouter.Handle
	}{
		{"GET", "/dashboard", dashboardc.DashboardPage},

		// kategori
		{"GET", "/kategori", kategoric.KategoriPage},
		{"POST", "/store_kategori", kategoric.StoreKategori},
		{"POST", "/delete_kategori", kategoric.DeleteKategori},

		// project
		{"GET", "/project", project.ProjectPage},
		{"POST", "/store_project", project.StoreProject},
		{"POST", "/delete_project", project.DeleteProject},

		// profil
		{"GET", "/profil", profil.ProfilPage},
		{"POST", "/store_profil", profil.StoreProfil},

		// layanan
		{"GET", "/layanan", layanan.LayananPage},
		{"POST", "/store_layanan", layanan.StoreLayanan},
		{"POST", "/delete_layanan", layanan.DeleteLayanan},

		// pesan
		{"GET", "/pesan", pesanc.PesanPage},
		{"POST", "/store_pesan", pesanc.StorePesan},
		{"POST", "/delete_pesan", pesanc.DeletePesan},

		// testimoni
		{"GET", "/testimoni", testimoni.TestimoniPage},
		{"POST", "/store_testimoni", testimoni.StoreTestimoni},
		{"POST", "/delete_testimoni", testimoni.DeleteTestimoni},

		// tim
		{"GET", "/tim", tim.TimPage},
		{"POST", "/store_tim", tim.StoreTim},
		{"POST", "/delete_tim", tim.DeleteTim},

		// section hero
		{"GET", "/section_hero", section_heroc.SectionHeroPage},
		{"POST", "/store_section_hero", section_heroc.SectionHeroPr},
	}

	for _, route := range authenticated {
		router.Handle(route.method, route.path, middleware.Adapt(route.handle, middleware.AuthMiddleware))
	}

	RegisterApiRoutes(router)
	return router
}

func RegisterApiRoutes(router *httprouter.Router) {

	authenticatedApi := []struct {
		method string
		path   string
		handle httprouter.Handle
	}{
		{"GET", "/api/section_hero", section_heroc.ApiSectionHero},
		{"GET", "/api/kategori", kategoric.ApiKategori},
		{"GET", "/api/project", project.ApiProject},
		{"GET", "/api/layanan", layanan.ApiLayanan},
		{"GET", "/api/testimoni", testimoni.ApiTestimoni},
		{"GET", "/api/tim", tim.ApiTim},
		{"GET", "/api/profil", profil.ApiProfil},
		{"GET", "/api/pesan", pesanc.ApiPesan},
		{"GET", "/api/visitor", visitor.ApiVisitor},
		{"GET", "/api/visitor_statistik", visitor.ApiVisitor},
	}
	for _, route := range authenticatedApi {
		router.Handle(route.method, route.path, middleware.Adapt(route.handle, middleware.ApiMiddleware))
	}
}
