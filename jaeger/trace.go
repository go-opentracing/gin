package jaeger

import (
	"github.com/gin-gonic/gin"
	"github.com/go-opentracing/jaeger"
)

func Trace(jaeger *jaeger.Jaeger) gin.HandlerFunc {
	return func(c *gin.Context) {
		tracer, closer := jaeger.Init()
		defer func() {
			_ = closer.Close()
		}()
		parentSpan := tracer.StartSpan(c.Request.URL.Path)
		defer parentSpan.Finish()

		c.Set("tracer", tracer)
		c.Set("parentSpan", parentSpan)

		c.Next()
	}
}
