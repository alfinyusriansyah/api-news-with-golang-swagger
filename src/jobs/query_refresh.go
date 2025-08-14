package jobs

import (
	"app/src/service"
	"context"
	"time"

	"github.com/sirupsen/logrus"
)

func StartQueryRefresher(svc service.UserSearchQueriesService, log *logrus.Logger) {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			log.Info("[QueryRefresher] Running refresh...")

			queries, err := svc.GetAllWithoutPagination()
			if err != nil {
				log.Errorf("[QueryRefresher] Failed to fetch queries: %v", err)
				continue
			}

			for _, q := range queries {
				// Gunakan context.Background atau timeout context
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
				defer cancel()

				// Preview berita langsung dengan context
				news, _, _, _, err := svc.PreviewByIDWithContext(ctx, q.ID, 1, 50)
				if err != nil {
					log.Errorf("[QueryRefresher] Failed to preview query %v: %v", q.ID, err)
					continue
				}

				// Simpan hasil preview
				if err := svc.SaveQueryResults(q.ID, news); err != nil {
					log.Errorf("[QueryRefresher] Failed to save results for query %v: %v", q.ID, err)
				}
			}
		}
	}()
}
