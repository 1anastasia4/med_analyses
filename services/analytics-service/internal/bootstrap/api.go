package bootstrap

import (
	"med_analyses/analytics-service/internal/api/analytics_service_api"
	"med_analyses/analytics-service/internal/consumer"
	"med_analyses/analytics-service/internal/services/analyticsService"
)

func InitAnalyticsAPI(svc analyticsService.AnalyticsServiceInterface) *analytics_service_api.AnalyticsServiceAPI {
	return analytics_service_api.NewAnalyticsServiceAPI(svc)
}

func InitKafkaConsumer(brokers []string, topic, groupID string, svc analyticsService.AnalyticsServiceInterface) *consumer.KafkaConsumer {
	return consumer.NewKafkaConsumer(brokers, topic, groupID, svc)
}
