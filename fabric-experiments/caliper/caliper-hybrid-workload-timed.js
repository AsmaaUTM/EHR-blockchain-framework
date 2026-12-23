'use strict';
/*
 * Same workload as caliper-hybrid-workload.js (identical chaincode calls and
 * arguments), plus per-transaction timing so that the revision can report
 * mean, standard deviation and percentiles of latency (Reviewer 3, comment 1).
 *
 * Each worker keeps its timings in memory and writes one CSV at the end of the
 * round, so the timing adds no I/O on the submission path.
 *
 * Output: $TXLOG_DIR/<round>-w<worker>.csv
 *   columns: round,worker,txIndex,startMs,endMs,latencyMs,status
 */

const fs = require('fs');
const path = require('path');
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');

const persistedRunIds = new Map();

class TimedHybridEHRWorkload extends WorkloadModuleBase {
    constructor() {
        super();
        this.txIndex = 0;
        this.runId = null;
        this.isReadRound = false;
        this.rows = [];
        this.roundName = 'round';
    }

    async initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext) {
        await super.initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext);

        this.isReadRound = roundArguments.isReadRound || false;
        this.roundName = roundArguments.roundName || `round${roundIndex}`;
        this.rows = [];

        if (!persistedRunIds.has(workerIndex)) {
            persistedRunIds.set(workerIndex, Math.random().toString(36).substr(2, 9));
        }
        this.runId = persistedRunIds.get(workerIndex);

        // identical key scheme to the original workload
        this.txIndex = this.isReadRound ? 1 * 10000 : roundIndex * 10000;
    }

    async submitTransaction() {
        this.txIndex++;
        const myIndex = this.txIndex;
        const patientId = `P_${this.runId}_W${this.workerIndex}_${myIndex}`;

        const request = this.isReadRound ? {
            contractId: 'ehr',
            contractFunction: 'GetPatientMetadata',
            invokerIdentity: 'admin',
            contractArguments: [patientId],
            readOnly: true
        } : {
            contractId: 'ehr',
            contractFunction: 'CreatePatientMetadata',
            invokerIdentity: 'admin',
            contractArguments: [
                patientId,
                `S_${myIndex}`,
                'mock-provider',
                `hash_${myIndex}`,
                '1024',
                Date.now().toString(),
                'true',
                'Caliper'
            ],
            readOnly: false
        };

        const start = Date.now();
        let status = 'ok';
        try {
            const res = await this.sutAdapter.sendRequests(request);
            const r = Array.isArray(res) ? res[0] : res;
            if (r && typeof r.IsCommitted === 'function' && !r.IsCommitted()) {
                status = 'fail';
            }
        } catch (e) {
            status = 'error';
        }
        const end = Date.now();
        this.rows.push(`${this.roundName},${this.workerIndex},${myIndex},${start},${end},${end - start},${status}`);
    }

    async cleanupWorkloadModule() {
        const dir = process.env.TXLOG_DIR || path.join(process.cwd(), 'txlogs');
        try {
            fs.mkdirSync(dir, { recursive: true });
            const safe = this.roundName.replace(/[^A-Za-z0-9_-]/g, '_');
            const file = path.join(dir, `${safe}-w${this.workerIndex}.csv`);
            const header = 'round,worker,txIndex,startMs,endMs,latencyMs,status\n';
            fs.writeFileSync(file, header + this.rows.join('\n') + '\n');
        } catch (e) {
            console.error(`Worker ${this.workerIndex}: could not write tx log: ${e.message}`);
        }
    }
}

module.exports.createWorkloadModule = () => new TimedHybridEHRWorkload();
