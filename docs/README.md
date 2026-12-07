# OpenAPI

OpenAPI 3.0.3: [openapi.json](openapi.json). После запуска API: `/swagger/` и `/swagger/openapi.json`. JWT bearer auth описана в спецификации. Выполните запрос выдачи токена, затем используйте Authorize.

Dockerfile устанавливает официальный Swagger UI 5.17.14 и встраивает его в бинарник. Для запуска Go напрямую выполните `bash scripts/install-swagger-ui.sh` перед сборкой. Если файлы не установлены, доступен локальный упрощённый интерфейс с полем JWT.
