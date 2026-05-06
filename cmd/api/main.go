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
	// Загружаем конфигурацию
	config.LoadConfig()

	// Формируем строку подключения к БД
	connStr := "host=" + config.AppConfig.DBHost +
		" port=" + config.AppConfig.DBPort +
		" user=" + config.AppConfig.DBUser +
		" password=" + config.AppConfig.DBPassword +
		" dbname=" + config.AppConfig.DBName +
		" sslmode=" + config.AppConfig.DBSSLMode

	// Подключаемся к базе данных
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	// Проверяем соединение с БД
	err = db.Ping()
	if err != nil {
		log.Fatal("Не удалось подключиться к БД:", err)
	}
	log.Println("✅ Успешно подключено к базе данных")

	// Создаем таблицы, если их нет
	if err := createTablesIfNotExist(db); err != nil {
		log.Fatal("Ошибка при создании таблиц:", err)
	}
	log.Println("✅ Таблицы проверены/созданы")

	// Создаем администратора по умолчанию
	if err := createDefaultAdmin(db); err != nil {
		log.Fatal("Ошибка при создании администратора:", err)
	}
	log.Println("✅ Администратор проверен/создан")

	// Создаем тестовые организации (опционально)
	if err := createTestOrganizations(db); err != nil {
		log.Printf("Предупреждение: не удалось создать тестовые организации: %v", err)
	}

	// Создаем репозитории
	userRepo := repository.NewUserRepository(db)
	orgRepo := repository.NewOrganizationRepository(db)
	objectRepo := repository.NewObjectRepository(db)
	tcRepo := repository.NewTechnicalConditionRepository(db)
	configRepo := repository.NewConfigRepository(db) // Новый репозиторий для конфигурации

	// Инициализируем глобальные настройки системы (36 МВт)
	if err := configRepo.InitSystemConfig(36.0); err != nil {
		log.Printf("Предупреждение: не удалось инициализировать настройки системы: %v", err)
	} else {
		log.Println("✅ Глобальные настройки системы инициализированы (36 МВт)")
	}

	// Создаем обработчики
	authHandler := handlers.NewAuthHandler(userRepo)
	userHandler := handlers.NewUserHandler(userRepo)
	orgHandler := handlers.NewOrganizationHandler(orgRepo)
	objectHandler := handlers.NewObjectHandler(objectRepo, configRepo)
	tcHandler := handlers.NewTechnicalConditionHandler(tcRepo, orgRepo, objectRepo)
	configHandler := handlers.NewConfigHandler(configRepo, objectRepo)

	// Запускаем периодическое обновление статусов ТУ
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

	// Настраиваем роутер Gin
	router := gin.Default()
	router.RedirectTrailingSlash = false

	// Увеличиваем максимальный размер загружаемого файла (20 МБ для PDF)
	router.MaxMultipartMemory = 20 << 20 // 20 MB

	// Настраиваем CORS для фронтенда
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Обработка OPTIONS запросов для preflight
	router.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(204)
	})

	// Публичные маршруты
	api := router.Group("/api")
	{
		api.POST("/auth/login", authHandler.Login)

		// Защищенные маршруты
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/profile", authHandler.GetProfile)

			// Управление пользователями (только админ)
			adminUsers := protected.Group("/users")
			adminUsers.Use(middleware.AdminMiddleware())
			{
				adminUsers.GET("/", userHandler.GetAllUsers)
				adminUsers.GET("/:id", userHandler.GetUserByID)
				adminUsers.POST("/", userHandler.CreateUser)
				adminUsers.PUT("/:id", userHandler.UpdateUser)
				adminUsers.DELETE("/:id", userHandler.DeleteUser)
			}

			// Управление организациями - все могут читать, только админ изменять
			organizations := protected.Group("/organizations")
			{
				// GET запросы доступны всем аутентифицированным пользователям
				organizations.GET("/", orgHandler.GetAllOrganizations)
				organizations.GET("/:id", orgHandler.GetOrganizationByID)

				// POST, PUT, DELETE только для админа
				organizations.POST("/", middleware.AdminMiddleware(), orgHandler.CreateOrganization)
				organizations.PUT("/:id", middleware.AdminMiddleware(), orgHandler.UpdateOrganization)
				organizations.DELETE("/:id", middleware.AdminMiddleware(), orgHandler.DeleteOrganization)
			}

			// Объекты - все могут читать, только админ может изменять
			objects := protected.Group("/objects")
			{
				objects.GET("/", objectHandler.GetAllObjects)
				objects.GET("/:id", objectHandler.GetObjectByID)
				objects.GET("/:id/stats", objectHandler.GetObjectStats)
				objects.GET("/:id/available-cells", objectHandler.GetAvailableCells)
				objects.GET("/:id/children", objectHandler.GetObjectChildren)
				objects.GET("/by-resource-type", objectHandler.GetObjectsByResourceType)
				objects.GET("/:id/summary", objectHandler.GetObjectSummary)

				objects.POST("/", middleware.AdminMiddleware(), objectHandler.CreateObject)
				objects.POST("/:id/add-cells", middleware.AdminMiddleware(), objectHandler.AddCells)
				objects.PUT("/:id", middleware.AdminMiddleware(), objectHandler.UpdateObject)
				objects.DELETE("/:id", middleware.AdminMiddleware(), objectHandler.DeleteObject)
			}

			// ТУ - все могут читать, только админ может изменять
			tc := protected.Group("/technical-conditions")
			{
				// Чтение доступно всем
				tc.GET("", tcHandler.GetAllTC)
				tc.GET("/stats", tcHandler.GetTCStats)
				tc.GET("/expiring", tcHandler.GetExpiringTC)
				tc.GET("/:id", tcHandler.GetTCByID)
				tc.GET("/:id/details", tcHandler.GetTCDetails)       // НОВОЕ: детальная информация
				tc.GET("/:id/document", tcHandler.DownloadDocument)  // Скачивание PDF
				tc.GET("/:id/document/view", tcHandler.ViewDocument) // Просмотр PDF
				tc.GET("/object/:objectId", tcHandler.GetObjectTC)
				tc.GET("/object/:objectId/cell/:cellNumber", tcHandler.GetCellInfo)

				// Изменение только для админа
				tc.POST("", middleware.AdminMiddleware(), tcHandler.CreateTC)
				tc.PUT("/:id", middleware.AdminMiddleware(), tcHandler.UpdateTC)
				tc.DELETE("/:id", middleware.AdminMiddleware(), tcHandler.DeleteTC)
			}

			// НОВОЕ: Управление мощностью системы (только админ)
			powerManagement := protected.Group("/power-management")
			powerManagement.Use(middleware.AdminMiddleware())
			{
				powerManagement.GET("/stats", configHandler.GetSystemStats)
				powerManagement.GET("/allocation", configHandler.GetAllocatedPower)
				powerManagement.POST("/substation/update", configHandler.UpdateSubstationPower)
			}

			// Дополнительные маршруты для проверки
			protected.GET("/check-availability", objectHandler.CheckAvailability)
		}
	}

	// Запускаем сервер
	log.Printf("🚀 Сервер запущен на порту %s", config.AppConfig.ServerPort)
	if err := router.Run(":" + config.AppConfig.ServerPort); err != nil {
		log.Fatal("Ошибка при запуске сервера:", err)
	}
}

// --- Создание таблиц ---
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
    resource_type VARCHAR(20) NOT NULL CHECK (resource_type IN ('electricity', 'water')),
    parent_id INTEGER REFERENCES objects(id) ON DELETE SET NULL,
    max_power_electricity_mw DECIMAL(10, 2),
    max_power_electricity_kw DECIMAL(10, 2),
    max_power_water_m3h DECIMAL(10, 2),
    max_power_water_m3d DECIMAL(10, 2),
    total_cells INTEGER DEFAULT 0,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);`

	technicalConditionsTable := `
CREATE TABLE IF NOT EXISTS technical_conditions (
    id SERIAL PRIMARY KEY,
    organization_id INTEGER REFERENCES organizations(id) ON DELETE CASCADE,
    object_id INTEGER REFERENCES objects(id) ON DELETE CASCADE,
    cell_number INTEGER NOT NULL CHECK (cell_number >= 0),
    tc_type VARCHAR(20) NOT NULL CHECK (tc_type IN ('temporary', 'permanent')),
    resource_type VARCHAR(20) NOT NULL CHECK (resource_type IN ('electricity', 'water')),
    tc_number VARCHAR(50) NOT NULL,
    power_amount DECIMAL(10, 2) NOT NULL,
    power_unit VARCHAR(10) NOT NULL CHECK (power_unit IN ('kw', 'mw', 'm3h', 'm3d')),
    issue_date DATE NOT NULL,
    expiry_date DATE,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'expired', 'cancelled')),
    document_link TEXT,
    document_file TEXT,
    notes TEXT,
    created_by INTEGER REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(object_id, cell_number, status)
);`

	// НОВОЕ: Таблица для глобальных настроек системы
	systemConfigTable := `
CREATE TABLE IF NOT EXISTS system_config (
    id SERIAL PRIMARY KEY,
    total_power_mw DECIMAL(10, 2) NOT NULL,
    total_power_kw DECIMAL(10, 2) NOT NULL,
    reserved_power_mw DECIMAL(10, 2) DEFAULT 0,
    reserved_power_kw DECIMAL(10, 2) DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Добавляем запись по умолчанию, если таблица пуста
INSERT INTO system_config (total_power_mw, total_power_kw)
SELECT 36, 36000
WHERE NOT EXISTS (SELECT 1 FROM system_config);
`

	// Добавляем колонку document_file если её нет (миграция для существующих БД)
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

	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_tc_organization ON technical_conditions(organization_id);`,
		`CREATE INDEX IF NOT EXISTS idx_tc_object ON technical_conditions(object_id);`,
		`CREATE INDEX IF NOT EXISTS idx_tc_resource_type ON technical_conditions(resource_type);`,
		`CREATE INDEX IF NOT EXISTS idx_tc_type ON technical_conditions(tc_type);`,
		`CREATE INDEX IF NOT EXISTS idx_tc_dates ON technical_conditions(issue_date, expiry_date);`,
		`CREATE INDEX IF NOT EXISTS idx_tc_object_cell ON technical_conditions(object_id, cell_number);`,
		`CREATE INDEX IF NOT EXISTS idx_objects_parent ON objects(parent_id);`,
		`CREATE INDEX IF NOT EXISTS idx_objects_resource_type ON objects(resource_type);`,
	}

	tables := []string{
		usersTable,
		organizationsTable,
		objectsTable,
		technicalConditionsTable,
		systemConfigTable,
		addDocumentFileColumn, // Добавляем миграцию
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

// --- Создание администратора ---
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

// --- Создание тестовых организаций ---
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
