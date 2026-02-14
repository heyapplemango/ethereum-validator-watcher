package key

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	bn "github.com/a41-official/ethereum-watcher/beaconnodeclient"
	gh "github.com/a41-official/ethereum-watcher/githubclient"

	log "github.com/sirupsen/logrus"
)

type nonActiveValidatorMap map[string]ValidatorData

type Service struct {
	bn            bn.BeaconNodeClient
	gh            gh.GitHubClient
	logger        *log.Logger
	bucketsLogged bool
}

func NewValidatorKeyService(logger *log.Logger, bn bn.BeaconNodeClient, gh gh.GitHubClient) *Service {
	return &Service{
		logger: logger,
		bn:     bn,
		gh:     gh,
	}
}

func (s *Service) InitKeys(ctx context.Context) (ValidatorIndexMap, SummaryMap, error) {
	keys, err := s.gh.FetchValidatorKeys()
	if err != nil {
		s.logger.WithError(err).Error("Failed to fetch validator keys")
		return nil, nil, err
	}

	if !s.bucketsLogged {
		s.logger.Infof("🔍 GitHub buckets loaded: %d", len(keys))
		for nodeID, keyList := range keys {
			s.logger.Infof("  📦 Bucket: %s, Keys: %d", nodeID, len(keyList))
		}
		s.bucketsLogged = true
	}

	activeValidators, nonActiveValidators, err := s.fetchKeys(ctx, keys)
	if err != nil {
		s.logger.WithError(err).Error("Failed to fetch keys")
		return nil, nil, err
	}

	summary := s.summarizeKeys(activeValidators, nonActiveValidators)
	return activeValidators, summary, nil
}

func (s *Service) fetchKeys(ctx context.Context, nodeKeys map[string][]string) (ValidatorIndexMap, nonActiveValidatorMap, error) {
	activeKey := make(ValidatorIndexMap)
	nonActiveKey := make(nonActiveValidatorMap)
	jobs := make(chan keyJob)
	results := make(chan keyResult)

	var workerWg sync.WaitGroup

	for i := 0; i < rateLimit; i++ {
		workerWg.Add(1)
		go s.worker(ctx, &workerWg, jobs, results)
	}

	go s.distributeJobs(ctx, nodeKeys, jobs)

	go func() {
		workerWg.Wait()
		close(results)
	}()

	var errs []error
	for res := range results {
		if res.err != nil {
			s.logger.WithError(res.err).Error("Failed to process batch")
			errs = append(errs, fmt.Errorf("batch for node %s failed: %w", res.nodeID, res.err))
			continue
		}
		for pubkey, indexStr := range res.activeKey {
			index, err := strconv.ParseUint(indexStr, 10, 64)
			if err != nil {
				s.logger.WithError(err).Errorf("Failed to parse validator index: %s", indexStr)
				continue
			}
			activeKey[index] = ValidatorData{
				NodeID:   res.nodeID,
				PubKey:   pubkey,
				Status:   ActiveOngoing,
				Provider: ExtractProvider(res.nodeID),
			}
		}
		for pubkey, status := range res.nonActiveKey {
			nonActiveKey[pubkey] = ValidatorData{
				NodeID:   res.nodeID,
				PubKey:   pubkey,
				Status:   status,
				Provider: ExtractProvider(res.nodeID),
			}
		}
	}

	if len(errs) > 0 {
		s.logger.WithField("error_count", len(errs)).Error("Encountered errors while processing keys")
		return activeKey, nonActiveKey, fmt.Errorf("encountered %d errors while fetching keys: %v", len(errs), errs)
	}

	s.logger.Info("All keys have been successfully processed.")
	return activeKey, nonActiveKey, nil
}

func (s *Service) worker(ctx context.Context, wg *sync.WaitGroup, jobs <-chan keyJob, results chan<- keyResult) {
	defer wg.Done()
	ticker := time.NewTicker(time.Second / time.Duration(rateLimit))
	defer ticker.Stop()

	for job := range jobs {
		select {
		case <-ticker.C:
			activeMap, nonActiveMap, err := s.fetchKeyWithRetry(ctx, job.batch)
			select {
			case results <- keyResult{nodeID: job.nodeID, activeKey: activeMap, nonActiveKey: nonActiveMap, err: err}:
			case <-ctx.Done():
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) distributeJobs(ctx context.Context, nodeKeys map[string][]string, jobs chan<- keyJob) {
	defer close(jobs)
	for nodeID, pubKeys := range nodeKeys {
		batches := splitPubKeys(pubKeys, batchSize)
		for _, batch := range batches {
			select {
			case jobs <- keyJob{nodeID: nodeID, batch: batch}:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (s *Service) summarizeKeys(activeValidators ValidatorIndexMap, nonActiveValidators nonActiveValidatorMap) map[string]Summary {
	nodeSummaries := make(map[string]Summary)
	nextSummary := func(nodeID string) Summary {
		summary := nodeSummaries[nodeID]
		summary.Total++
		return summary
	}

	for _, data := range nonActiveValidators {
		summary := nextSummary(data.NodeID)
		switch data.Status {
		case NotUsed:
			summary.NotUsed++
		case ActiveExited:
			summary.ActiveExited++
		case ActiveSlashed:
			summary.ActiveSlashed++
		case ExitedUnslashed:
			summary.ExitedUnslashed++
		case ExitedSlashed:
			summary.ExitedSlashed++
		case PendingInitialized:
			summary.PendingInitialized++
		case PendingQueued:
			summary.PendingQueued++
		case WithdrawalPossible:
			summary.WithdrawalPossible++
		case WithdrawalDone:
			summary.WithdrawalDone++
		case ActiveExiting:
			summary.ActiveExiting++
		default:
			s.logger.Printf("Unknown status: %s for node id %s", data.Status, data.NodeID)
		}

		nodeSummaries[data.NodeID] = summary
	}

	for _, data := range activeValidators {
		summary := nextSummary(data.NodeID)
		summary.ActiveOngoing++
		nodeSummaries[data.NodeID] = summary
	}

	return nodeSummaries
}

func (s *Service) fetchKeyWithRetry(ctx context.Context, pubKeys []string) (map[string]string, map[string]string, error) {
	activeValidatorInfoMap := make(map[string]string)
	nonActiveValidatorInfoMap := make(map[string]string)

	for _, key := range pubKeys {
		nonActiveValidatorInfoMap[key] = NotUsed
	}

	err := s.retryableRequest(ctx, func() (bool, error) {
		validatorInfo, fetchErr := s.bn.GetValidators(ctx, pubKeys)
		if fetchErr != nil {
			s.logger.WithError(fetchErr).Warning("Failed to fetch validators info, will retry")
			return true, fetchErr
		}
		for _, validator := range *validatorInfo {
			if validator.Status == ActiveOngoing {
				activeValidatorInfoMap[validator.Validator.Pubkey] = validator.Index
				delete(nonActiveValidatorInfoMap, validator.Validator.Pubkey)
			} else {
				nonActiveValidatorInfoMap[validator.Validator.Pubkey] = validator.Status
			}
		}
		return false, nil
	})

	if err != nil {
		return nil, nil, err
	}
	return activeValidatorInfoMap, nonActiveValidatorInfoMap, nil
}

func splitPubKeys(pubKeys []string, batchSize int) [][]string {
	var batches [][]string
	for i := 0; i < len(pubKeys); i += batchSize {
		end := i + batchSize
		if end > len(pubKeys) {
			end = len(pubKeys)
		}
		batches = append(batches, pubKeys[i:end])
	}
	return batches
}

func (s *Service) retryableRequest(ctx context.Context, attemptFunc func() (retry bool, err error)) error {
	backoff := time.Second
	for i := 0; i < maxRetries; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			retry, err := attemptFunc()
			if !retry || err == nil {
				return err
			}
			time.Sleep(backoff)
			backoff *= 2
		}
	}
	err := fmt.Errorf("max retries exceeded")
	s.logger.Error(err)
	return err
}
