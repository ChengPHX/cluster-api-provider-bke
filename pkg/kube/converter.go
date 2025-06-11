package kube // convertWithMapper converts the given object with the optional provided
import (
	"sync"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
)

var k8sNativeScheme *runtime.Scheme
var k8sNativeSchemeOnce sync.Once

// AsVersioned converts the given info into a runtime.Object with the correct
// group and version set
func AsVersioned(obj runtime.Object, mapping *meta.RESTMapping) runtime.Object {
	return convertWithMapper(obj, mapping)
}
