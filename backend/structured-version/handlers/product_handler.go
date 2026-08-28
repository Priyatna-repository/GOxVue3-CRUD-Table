package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"golearn/structured-version/models"
	"golearn/structured-version/repository"
)

type ProductHandler struct {
	repo repository.ProductRepository
	// field-nya masih bertipe INTERFACE yang sama persis kayak versi net/http.
	// Cuma cara nerima request & ngirim response-nya yang beda (pakai gin.Context).
}

func NewProductHandler(repo repository.ProductRepository) *ProductHandler {
	return &ProductHandler{repo: repo}
}

func (h *ProductHandler) List(c *gin.Context) {
	products, err := h.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	product, err := h.repo.GetByID(id)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Create(c *gin.Context) {
	var input models.Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	created, err := h.repo.Create(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var input models.Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	updated, err := h.repo.Update(id, input)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	err = h.repo.Delete(id)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// package handlers

// import (
// 	"database/sql"
// 	"encoding/json"
// 	"net/http"
// 	"strconv"

// 	"golearn/structured-version/models"
// 	"golearn/structured-version/repository"
// )

// type ProductHandler struct {
// 	repo repository.ProductRepository
// 	// field ini bertipe INTERFACE, bukan struct Postgres konkret.
// 	// Handler ini gak tau dan gak peduli data disimpan di Postgres/MySQL/apapun.
// }

// func NewProductHandler(repo repository.ProductRepository) *ProductHandler {
// 	return &ProductHandler{repo: repo}
// }

// func writeJSON(w http.ResponseWriter, status int, data any) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)
// 	json.NewEncoder(w).Encode(data)
// }

// func writeError(w http.ResponseWriter, status int, message string) {
// 	writeJSON(w, status, map[string]string{"error": message})
// }

// func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
// 	products, err := h.repo.GetAll()
// 	if err != nil {
// 		writeError(w, http.StatusInternalServerError, err.Error())
// 		return
// 	}
// 	writeJSON(w, http.StatusOK, products)
// }

// func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
// 	id, err := strconv.Atoi(r.PathValue("id"))
// 	if err != nil {
// 		writeError(w, http.StatusBadRequest, "invalid id")
// 		return
// 	}

// 	product, err := h.repo.GetByID(id)
// 	if err == sql.ErrNoRows {
// 		writeError(w, http.StatusNotFound, "product not found")
// 		return
// 	} else if err != nil {
// 		writeError(w, http.StatusInternalServerError, err.Error())
// 		return
// 	}

// 	writeJSON(w, http.StatusOK, product)
// }

// func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
// 	var input models.Product
// 	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
// 		writeError(w, http.StatusBadRequest, "invalid request body")
// 		return
// 	}

// 	created, err := h.repo.Create(input)
// 	if err != nil {
// 		writeError(w, http.StatusInternalServerError, err.Error())
// 		return
// 	}

// 	writeJSON(w, http.StatusCreated, created)
// }

// func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
// 	id, err := strconv.Atoi(r.PathValue("id"))
// 	if err != nil {
// 		writeError(w, http.StatusBadRequest, "invalid id")
// 		return
// 	}

// 	var input models.Product
// 	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
// 		writeError(w, http.StatusBadRequest, "invalid request body")
// 		return
// 	}

// 	updated, err := h.repo.Update(id, input)
// 	if err == sql.ErrNoRows {
// 		writeError(w, http.StatusNotFound, "product not found")
// 		return
// 	} else if err != nil {
// 		writeError(w, http.StatusInternalServerError, err.Error())
// 		return
// 	}

// 	writeJSON(w, http.StatusOK, updated)
// }

// func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
// 	id, err := strconv.Atoi(r.PathValue("id"))
// 	if err != nil {
// 		writeError(w, http.StatusBadRequest, "invalid id")
// 		return
// 	}

// 	err = h.repo.Delete(id)
// 	if err == sql.ErrNoRows {
// 		writeError(w, http.StatusNotFound, "product not found")
// 		return
// 	} else if err != nil {
// 		writeError(w, http.StatusInternalServerError, err.Error())
// 		return
// 	}

// 	w.WriteHeader(http.StatusNoContent)
// }
