package internal
import (
	"fmt"
	"time"

)

type Order struct {
    ID       string
	Name     string
	CompanyName string
	Quanity_left int64
	OrderTime time.Time

    Side     string
    Quantity int64
    Price    int64
}

func main(){




}
