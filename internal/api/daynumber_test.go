package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

// TestEveryListNamesAnOrderByItsNumber: the daily number an order opens with
// (ADR-431) is on the order, on the till's open tickets and the day's
// orders, and on the kitchen's ticket, so no screen needs the ord_ id.
func TestEveryListNamesAnOrderByItsNumber(t *testing.T) {
	r := newRegister(t)
	open := func() (string, int64) {
		t.Helper()
		status, res, apiErr := r.call(t, http.MethodPost, "/api/v1/orders", `{"channel":"counter","service":"takeaway","covers":0}`)
		if status != http.StatusCreated {
			t.Fatalf("open: %d %+v", status, apiErr)
		}
		return res.Order.ID, res.Order.Number
	}
	first, n1 := open()
	second, n2 := open()
	if n1 != 1 || n2 != 2 {
		t.Fatalf("the day's first two orders are #%d and #%d", n1, n2)
	}

	read := func(path string, into any) {
		t.Helper()
		rec := send(r.handler, http.MethodGet, path, "", r.asStaff(r.staffToken))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	numbers := func(ids []string, nums []int64) map[string]int64 {
		out := map[string]int64{}
		for i, id := range ids {
			out[id] = nums[i]
		}
		return out
	}

	var one orderResponse
	read("/api/v1/orders/"+second, &one)
	if one.Number != 2 {
		t.Errorf("the order reads as #%d", one.Number)
	}

	var openList openTicketsResponse
	read("/api/v1/orders", &openList)
	var ids []string
	var nums []int64
	for _, o := range openList.Orders {
		ids, nums = append(ids, o.ID), append(nums, o.Number)
	}
	if got := numbers(ids, nums); got[first] != 1 || got[second] != 2 {
		t.Errorf("the open tickets say %v", got)
	}

	var day dayOrdersResponse
	read("/api/v1/orders/today", &day)
	ids, nums = nil, nil
	for _, o := range day.Orders {
		ids, nums = append(ids, o.ID), append(nums, o.Number)
	}
	if got := numbers(ids, nums); got[first] != 1 || got[second] != 2 {
		t.Errorf("the day's orders say %v", got)
	}

	// On the kitchen's board, the ticket carries its order's number.
	r.ok(t, http.MethodPost, "/api/v1/orders/"+second+"/lines",
		`{"item_id":1,"name":"Masala dosa","qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+second+"/send", `{"station":"kitchen"}`)
	var board kitchenBoardResponse
	read("/api/v1/kitchen/kitchen/tickets", &board)
	if len(board.Tickets) != 1 || board.Tickets[0].OrderID != second || board.Tickets[0].Number != 2 {
		t.Errorf("the kitchen's ticket: %+v", board.Tickets)
	}
}
