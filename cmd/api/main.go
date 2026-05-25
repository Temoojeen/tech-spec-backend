package main

import (
	"database/sql"
	"log"
	"tech-spec-backend/internal/config"
	"tech-spec-backend/internal/handlers"
	"tech-spec-backend/internal/middleware"
	"tech-spec-backend/internal/repository"
	"tech-spec-backend/internal/utils"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	config.LoadConfig()

	connStr := "host=" + config.AppConfig.DBHost +
		" port=" + config.AppConfig.DBPort +
		" user=" + config.AppConfig.DBUser +
		" password=" + config.AppConfig.DBPassword +
		" dbname=" + config.AppConfig.DBName +
		" sslmode=" + config.AppConfig.DBSSLMode

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Не удалось подключиться к БД:", err)
	}
	log.Println("✅ Успешно подключено к базе данных")

	if err := createTablesIfNotExist(db); err != nil {
		log.Fatal("Ошибка при создании таблиц:", err)
	}
	log.Println("✅ Таблицы проверены/созданы")

	if err := createDefaultAdmin(db); err != nil {
		log.Fatal("Ошибка при создании администратора:", err)
	}
	log.Println("✅ Администратор проверен/создан")

	if err := createTestOrganizations(db); err != nil {
		log.Printf("Предупреждение: не удалось создать тестовые организации: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	orgRepo := repository.NewOrganizationRepository(db)
	objectRepo := repository.NewObjectRepository(db)
	cellRepo := repository.NewCellRepository(db)
	tcRepo := repository.NewTechnicalConditionRepository(db)
	configRepo := repository.NewConfigRepository(db)

	// Инициализируем глобальные настройки системы (50 МВт)
	if err := configRepo.InitSystemConfig(50.0); err != nil {
		log.Printf("Предупреждение: не удалось инициализировать настройки системы: %v", err)
	} else {
		log.Println("✅ Глобальные настройки системы инициализированы (50 МВт)")
	}

	authHandler := handlers.NewAuthHandler(userRepo)
	userHandler := handlers.NewUserHandler(userRepo)
	orgHandler := handlers.NewOrganizationHandler(orgRepo)
	objectHandler := handlers.NewObjectHandler(objectRepo, cellRepo, configRepo)
	tcHandler := handlers.NewTechnicalConditionHandler(tcRepo, orgRepo, objectRepo, cellRepo)
	configHandler := handlers.NewConfigHandler(configRepo, objectRepo)

	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			log.Println("🔄 Проверка и обновление статусов ТУ...")
			if err := tcRepo.UpdateExpiredStatus(); err != nil {
				log.Printf("❌ Ошибка при обновлении статусов: %v", err)
			} else {
				log.Println("✅ Статусы ТУ обновлены")
			}
		}
	}()

	router := gin.Default()
	router.RedirectTrailingSlash = false
	router.MaxMultipartMemory = 20 << 20

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(204)
	})

	api := router.Group("/api")
	{
		api.POST("/auth/login", authHandler.Login)

		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/profile", authHandler.GetProfile)

			adminUsers := protected.Group("/users")
			adminUsers.Use(middleware.AdminMiddleware())
			{
				adminUsers.GET("/", userHandler.GetAllUsers)
				adminUsers.GET("/:id", userHandler.GetUserByID)
				adminUsers.POST("/", userHandler.CreateUser)
				adminUsers.PUT("/:id", userHandler.UpdateUser)
				adminUsers.DELETE("/:id", userHandler.DeleteUser)
			}

			organizations := protected.Group("/organizations")
			{
				organizations.GET("/", orgHandler.GetAllOrganizations)
				organizations.GET("/:id", orgHandler.GetOrganizationByID)
				organizations.POST("/", middleware.AdminMiddleware(), orgHandler.CreateOrganization)
				organizations.PUT("/:id", middleware.AdminMiddleware(), orgHandler.UpdateOrganization)
				organizations.DELETE("/:id", middleware.AdminMiddleware(), orgHandler.DeleteOrganization)
			}

			objects := protected.Group("/objects")
			{
				objects.GET("/", objectHandler.GetAllObjects)
				objects.GET("/:id", objectHandler.GetObjectByID)
				objects.GET("/:id/stats", objectHandler.GetObjectStats)
				objects.GET("/:id/cells", objectHandler.GetObjectCells)
				objects.GET("/:id/children", objectHandler.GetObjectChildren)
				objects.GET("/:id/summary", objectHandler.GetObjectSummary)

				objects.POST("/", middleware.AdminMiddleware(), objectHandler.CreateObject)
				objects.POST("/:id/cells", middleware.AdminMiddleware(), objectHandler.AddCells)
				objects.PUT("/:id/cells/:cellId", middleware.AdminMiddleware(), objectHandler.UpdateCell)
				objects.DELETE("/:id/cells/:cellId", middleware.AdminMiddleware(), objectHandler.DeleteCell)
				objects.PUT("/:id", middleware.AdminMiddleware(), objectHandler.UpdateObject)
				objects.DELETE("/:id", middleware.AdminMiddleware(), objectHandler.DeleteObject)
			}

			tc := protected.Group("/technical-conditions")
			{
				tc.GET("", tcHandler.GetAllTC)
				tc.GET("/stats", tcHandler.GetTCStats)
				tc.GET("/expiring", tcHandler.GetExpiringTC)
				tc.GET("/:id", tcHandler.GetTCByID)
				tc.GET("/:id/details", tcHandler.GetTCDetails)
				tc.GET("/:id/document", tcHandler.DownloadDocument)
				tc.GET("/:id/document/view", tcHandler.ViewDocument)
				tc.GET("/object/:objectId", tcHandler.GetObjectTC)

				tc.POST("", middleware.AdminMiddleware(), tcHandler.CreateTC)
				tc.PUT("/:id", middleware.AdminMiddleware(), tcHandler.UpdateTC)
				tc.DELETE("/:id", middleware.AdminMiddleware(), tcHandler.DeleteTC)
			}

			powerManagement := protected.Group("/power-management")
			powerManagement.Use(middleware.AdminMiddleware())
			{
				powerManagement.GET("/stats", configHandler.GetSystemStats)
				powerManagement.GET("/allocation", configHandler.GetAllocatedPower)
				powerManagement.POST("/substation/update", configHandler.UpdateSubstationPower)
				powerManagement.PUT("/total-power", configHandler.UpdateTotalPower)
			}

			protected.GET("/check-availability", objectHandler.CheckAvailability)
		}
	}

	log.Printf("🚀 Сервер запущен на порту %s", config.AppConfig.ServerPort)
	if err := router.Run(":" + config.AppConfig.ServerPort); err != nil {
		log.Fatal("Ошибка при запуске сервера:", err)
	}
}

func createTablesIfNotExist(db *sql.DB) error {
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'user')),
		organization_name VARCHAR(200),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	organizationsTable := `
	CREATE TABLE IF NOT EXISTS organizations (
		id SERIAL PRIMARY KEY,
		name VARCHAR(200) UNIQUE NOT NULL,
		bin VARCHAR(20),
		address TEXT,
		contact_person VARCHAR(100),
		contact_phone VARCHAR(20),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	objectsTable := `
CREATE TABLE IF NOT EXISTS objects (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) UNIQUE NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('substation', 'tp', 'kru', 'vl', 'kl')),
    parent_id INTEGER REFERENCES objects(id) ON DELETE SET NULL,
    max_power_electricity_mw DECIMAL(10, 2),
    max_power_electricity_kw DECIMAL(10, 2),
    voltage_high DECIMAL(10, 2),
    power_high DECIMAL(10, 2),
    voltage_low DECIMAL(10, 2),
    power_low DECIMAL(10, 2),
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);`

	cellsTable := `
CREATE TABLE IF NOT EXISTS cells (
    id SERIAL PRIMARY KEY,
    object_id INTEGER NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    side VARCHAR(10) CHECK (side IN ('high', 'low')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);`

	technicalConditionsTable := `
CREATE TABLE IF NOT EXISTS technical_conditions (
    id SERIAL PRIMARY KEY,
    organization_id INTEGER REFERENCES organizations(id) ON DELETE CASCADE,
    object_id INTEGER REFERENCES objects(id) ON DELETE CASCADE,
    cell_id INTEGER REFERENCES cells(id) ON DELETE SET NULL,
    tc_type VARCHAR(20) NOT NULL CHECK (tc_type IN ('temporary', 'permanent')),
    tc_number VARCHAR(50) NOT NULL,
    power_amount DECIMAL(10, 2) NOT NULL,
    power_unit VARCHAR(10) NOT NULL CHECK (power_unit IN ('kw', 'mw')),
    issue_date DATE NOT NULL,
    expiry_date DATE,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'expired', 'cancelled')),
    document_link TEXT,
    document_file TEXT,
    document_file_name VARCHAR(255),
    notes TEXT,
    created_by INTEGER REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);`

	systemConfigTable := `
CREATE TABLE IF NOT EXISTS system_config (
    id SERIAL PRIMARY KEY,
    total_power_mw DECIMAL(10, 2) NOT NULL,
    total_power_kw DECIMAL(10, 2) NOT NULL,
    reserved_power_mw DECIMAL(10, 2) DEFAULT 0,
    reserved_power_kw DECIMAL(10, 2) DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO system_config (total_power_mw, total_power_kw)
SELECT 50, 50000
WHERE NOT EXISTS (SELECT 1 FROM system_config);
`

	addDocumentFileColumn := `
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'technical_conditions' AND column_name = 'document_file'
    ) THEN
        ALTER TABLE technical_conditions ADD COLUMN document_file TEXT;
    END IF;
END $$;
`

	addCellIDColumn := `
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'technical_conditions' AND column_name = 'cell_id'
    ) THEN
        ALTER TABLE technical_conditions ADD COLUMN cell_id INTEGER REFERENCES cells(id) ON DELETE SET NULL;
    END IF;
END $$;
`

	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_tc_organization ON technical_conditions(organization_id);`,
		`CREATE INDEX IF NOT EXISTS idx_tc_object ON technical_conditions(object_id);`,
		`CREATE INDEX IF NOT EXISTS idx_tc_cell ON technical_conditions(cell_id);`,
		`CREATE INDEX IF NOT EXISTS idx_tc_type ON technical_conditions(tc_type);`,
		`CREATE INDEX IF NOT EXISTS idx_tc_dates ON technical_conditions(issue_date, expiry_date);`,
		`CREATE INDEX IF NOT EXISTS idx_objects_parent ON objects(parent_id);`,
		`CREATE INDEX IF NOT EXISTS idx_cells_object ON cells(object_id);`,
	}

	tables := []string{
		usersTable,
		organizationsTable,
		objectsTable,
		cellsTable,
		technicalConditionsTable,
		systemConfigTable,
		addDocumentFileColumn,
		addCellIDColumn,
	}

	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}

	for _, index := range indexes {
		if _, err := db.Exec(index); err != nil {
			log.Printf("Предупреждение: не удалось создать индекс: %v", err)
		}
	}

	return nil
}

func createDefaultAdmin(db *sql.DB) error {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE email = 'tc_admin@sez.com' OR username = 'tc_admin'`).Scan(&count)
	if err != nil {
		return err
	}

	if count > 0 {
		log.Println("Администратор уже существует, пропускаем создание")
		return nil
	}

	hashedPassword, err := utils.HashPassword("123456")
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		INSERT INTO users (username, password_hash, email, role, organization_name)
		VALUES ($1, $2, $3, $4, $5)
	`,
		"tc_admin",
		hashedPassword,
		"tc_admin@sez.com",
		"admin",
		"Administrator",
	)
	if err != nil {
		return err
	}

	log.Println("✅ Создан администратор по умолчанию: tc_admin@sez.com")
	return nil
}

func createTestOrganizations(db *sql.DB) error {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM organizations`).Scan(&count)
	if err != nil {
		return err
	}

	if count > 0 {
		log.Println("Организации уже существуют, пропускаем создание")
		return nil
	}

	organizations := []struct {
		name string
		bin  string
	}{
		{"ООО 'ЭнергоСтрой'", "7701234567"},
		{"АО 'Водоканал'", "7707654321"},
		{"ТОО 'ПромЭнерго'", "7801122334"},
		{"ИП Иванов", "1234567890"},
		{"ООО 'ТехноСервис'", "7712345678"},
	}

	for _, org := range organizations {
		_, err = db.Exec(`
			INSERT INTO organizations (name, bin, created_at, updated_at)
			VALUES ($1, $2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		`, org.name, org.bin)
		if err != nil {
			log.Printf("Ошибка при создании организации %s: %v", org.name, err)
			continue
		}
	}

	log.Println("✅ Созданы тестовые организации")
	return nil
}
