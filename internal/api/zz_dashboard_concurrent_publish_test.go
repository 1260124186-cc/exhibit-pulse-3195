package api_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"example.com/exhibit-pulse/internal/api"
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/service"
	"example.com/exhibit-pulse/internal/store"
)
func dashboardHandler(t *testing.T) http.Handler { t.Helper(); repository:=store.NewMemory(); if err:=store.LoadDemo(repository,time.Date(2026,8,24,9,0,0,0,time.UTC));err!=nil{t.Fatal(err)};return api.New(service.New(repository,id.NewGenerator(),clock.System{})) }
func dashboardCall(handler http.Handler, method,path,body string) *httptest.ResponseRecorder { r:=httptest.NewRequest(method,path,bytes.NewBufferString(body)); if body!=""{r.Header.Set("Content-Type","application/json")}; w:=httptest.NewRecorder();handler.ServeHTTP(w,r);return w }
func TestDashboardConcurrentWithPublishIsRaceFree(t *testing.T) {
	handler:=dashboardHandler(t); rotation:="/api/rotations/rotation-demo-001"
	for _, step:=range []struct{path,body string}{{rotation+"/submit",""},{rotation+"/approve",`{"note":"ready"}`}} { if w:=dashboardCall(handler,http.MethodPost,step.path,step.body);w.Code!=http.StatusOK{t.Fatalf("%s: %d %s",step.path,w.Code,w.Body.String())} }
	if w:=dashboardCall(handler,http.MethodGet,"/api/dashboard","");w.Code!=http.StatusOK{t.Fatal(w.Code)}
	start:=make(chan struct{}); var group sync.WaitGroup
	for i:=0;i<24;i++ { group.Add(1); go func(){defer group.Done();<-start; if w:=dashboardCall(handler,http.MethodGet,"/api/dashboard","");w.Code!=http.StatusOK{t.Errorf("dashboard: %d",w.Code)} }() }
	group.Add(1); go func(){defer group.Done();<-start; if w:=dashboardCall(handler,http.MethodPost,rotation+"/publish","");w.Code!=http.StatusOK{t.Errorf("publish: %d %s",w.Code,w.Body.String())} }()
	close(start);group.Wait()
	if w:=dashboardCall(handler,http.MethodGet,"/api/dashboard","");w.Code!=http.StatusOK{t.Fatalf("final dashboard: %d",w.Code)}
}
