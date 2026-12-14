package bootstrap

import (
	"med_analyses/data-service/internal/producer"
	"med_analyses/data-service/internal/services/dataService"
	"med_analyses/data-service/internal/storage/analysis"
	"med_analyses/data-service/internal/storage/patient"
)

func InitKafkaProducer(brokers []string, topic string) producer.KafkaProducer {
	return producer.NewKafkaProducer(brokers, topic)
}

func InitDataService(
	patientRepo patient.Repository,
	analysisRepo analysis.Repository,
	prod producer.KafkaProducer,
) dataService.DataServiceInterface {
	return dataService.NewDataService(patientRepo, analysisRepo, prod)
}
