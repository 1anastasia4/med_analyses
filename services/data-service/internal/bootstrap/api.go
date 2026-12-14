package bootstrap

import (
	"med_analyses/data-service/internal/api/data_service_api"
	"med_analyses/data-service/internal/services/dataService"
)

func InitDataAPI(svc dataService.DataServiceInterface, grpcAddr string) (*data_service_api.DataServiceAPI, error) {
	return data_service_api.NewDataServiceAPI(svc), nil
}
