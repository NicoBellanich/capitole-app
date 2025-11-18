package docs

import "net/http"

// openAPISpec is a minimal OpenAPI 3.0.3 YAML that documents the API.
// Keep this in sync with handlers and README.
const openAPISpec = `openapi: 3.0.3
info:
  title: Catalog API
  version: 1.0.0
servers:
  - url: http://localhost:${HTTP_PORT}
paths:
  /catalog:
    get:
      summary: List products
      parameters:
        - in: query
          name: offset
          schema: { type: integer, minimum: 0 }
        - in: query
          name: limit
          schema: { type: integer, minimum: 1, maximum: 100, default: 10 }
        - in: query
          name: category
          schema: { type: string }
        - in: query
          name: priceLessThan
          schema: { type: string, description: Decimal monetary amount }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  total:
                    type: integer
                  products:
                    type: array
                    items:
                      $ref: '#/components/schemas/Product'
        '400': { description: Invalid parameters }
        '500': { description: Server error }
  /catalog/{code}:
    get:
      summary: Get product by code
      parameters:
        - in: path
          name: code
          required: true
          schema: { type: string }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  product:
                    $ref: '#/components/schemas/Product'
        '404': { description: Not found }
        '500': { description: Server error }
  /categories:
    get:
      summary: List categories
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  categories:
                    type: array
                    items:
                      $ref: '#/components/schemas/Category'
        '500': { description: Server error }
    post:
      summary: Create category
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CategoryInput'
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  category:
                    $ref: '#/components/schemas/Category'
        '400': { description: Invalid JSON }
        '409': { description: Category already exists }
        '500': { description: Server error }
components:
  schemas:
    Money:
      type: string
      description: Decimal monetary amount, e.g. '123.45'
    Product:
      type: object
      properties:
        code: { type: string }
        name: { type: string }
        price: { $ref: '#/components/schemas/Money' }
        category: { type: string, nullable: true }
        variants:
          type: array
          items:
            $ref: '#/components/schemas/Variant'
    Variant:
      type: object
      properties:
        code: { type: string }
        price: { $ref: '#/components/schemas/Money' }
    Category:
      type: object
      properties:
        code: { type: string }
        name: { type: string }
    CategoryInput:
      type: object
      required: [code, name]
      properties:
        code: { type: string }
        name: { type: string }
`

// SwaggerSpecHandler serves the OpenAPI YAML spec.
func SwaggerSpecHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write([]byte(openAPISpec))
}

// SwaggerUIHandler serves a simple Swagger UI pointing to /swagger.yaml.
func SwaggerUIHandler(w http.ResponseWriter, r *http.Request) {
	const html = `<!doctype html>
<html>
  <head>
    <meta charset="utf-8" />
    <title>Swagger UI</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css" />
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
    <script>
      window.ui = SwaggerUIBundle({
        url: '/swagger.yaml',
        dom_id: '#swagger-ui'
      });
    </script>
  </body>
</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}
