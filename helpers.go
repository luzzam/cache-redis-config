
import "sync"
var (
    mutex sync.Mutex
    counter int
)
func Increment() int {
    mutex.Lock()
    defer mutex.Unlock()
    counter++
    return counter
}


type WebResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   string      `json:"error,omitempty"`
}

