'use strict';
/*
 * Realistic-workload variant (Reviewer 1). Instead of synthetic placeholder
 * values, every transaction anchors a real encrypted EHR record produced by
 * synthea/prepare-records.js: the real SHA-256 of the stored ciphertext, the
 * real object identifier, the real ciphertext size and the clinical record
 * type. Rounds, rates and the chaincode function are the same as the main
 * benchmark, so results are directly comparable with Configuration C.
 *
 * roundArguments:
 *   manifest   path to manifest.csv (relative to the Caliper workspace)
 *   isReadRound, roundName  as in the timed workload
 */

const fs = require('fs');
const path = require('path');
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');

const persistedRunIds = new Map();
let manifestCache = null;

function loadManifest(file) {
    if (manifestCache) return manifestCache;
    const lines = fs.readFileSync(file, 'utf8').trim().split('\n');
    const header = lines.shift().split(',');
    const idx = name => header.indexOf(name);
    manifestCache = lines.map(l => {
        const c = l.split(',');
        return {
            patientId: c[idx('patientId')],
            recordType: c[idx('recordType')],
            cipherBytes: c[idx('cipherBytes')],
            sha256: c[idx('sha256')],
            oid: c[idx('oid')]
        };
    });
    return manifestCache;
}

class SyntheaEHRWorkload extends WorkloadModuleBase {
    async initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext) {
        await super.initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext);
        this.isReadRound = roundArguments.isReadRound || false;
        this.roundName = roundArguments.roundName || `round${roundIndex}`;
        this.rows = [];
        const mf = path.resolve(process.env.SYNTHEA_MANIFEST || roundArguments.manifest || 'revision-results/synthea/manifest.csv');
        const all = loadManifest(mf);
        // each worker uses its own share of the records
        this.records = all.filter((_, i) => i % totalWorkers === workerIndex);
        if (!this.records.length) throw new Error(`No records for worker ${workerIndex} in ${mf}`);

        if (!persistedRunIds.has(workerIndex)) {
            persistedRunIds.set(workerIndex, Math.random().toString(36).substr(2, 9));
        }
        this.runId = persistedRunIds.get(workerIndex);
        this.txIndex = this.isReadRound ? 1 * 10000 : roundIndex * 10000;
    }

    async submitTransaction() {
        this.txIndex++;
        const myIndex = this.txIndex;
        const rec = this.records[myIndex % this.records.length];
        // ledger key: one entry per record anchor
        const key = `EHR_${this.runId}_W${this.workerIndex}_${myIndex}`;

        const request = this.isReadRound ? {
            contractId: 'ehr',
            contractFunction: 'GetPatientMetadata',
            invokerIdentity: 'admin',
            contractArguments: [key],
            readOnly: true
        } : {
            contractId: 'ehr',
            contractFunction: 'CreatePatientMetadata',
            invokerIdentity: 'admin',
            contractArguments: [
                key,                     // record key (patient reference + record)
                rec.oid,                 // storageId: content address in the off-chain store
                'local-ssd',             // provider
                rec.sha256,              // integrityHash: SHA-256 over the stored ciphertext
                String(rec.cipherBytes), // size of the encrypted object
                Date.now().toString(),
                'true',
                `${rec.recordType}:${rec.patientId}`  // source: record type and patient
            ],
            readOnly: false
        };

        const start = Date.now();
        let status = 'ok';
        try {
            const res = await this.sutAdapter.sendRequests(request);
            const r = Array.isArray(res) ? res[0] : res;
            if (r && typeof r.IsCommitted === 'function' && !r.IsCommitted()) status = 'fail';
        } catch (e) {
            status = 'error';
        }
        const end = Date.now();
        this.rows.push(`${this.roundName},${this.workerIndex},${myIndex},${start},${end},${end - start},${status},${rec.recordType},${rec.cipherBytes}`);
    }

    async cleanupWorkloadModule() {
        const dir = process.env.TXLOG_DIR || path.join(process.cwd(), 'txlogs');
        try {
            fs.mkdirSync(dir, { recursive: true });
            const safe = this.roundName.replace(/[^A-Za-z0-9_-]/g, '_');
            fs.writeFileSync(path.join(dir, `${safe}-w${this.workerIndex}.csv`),
                'round,worker,txIndex,startMs,endMs,latencyMs,status,recordType,cipherBytes\n' + this.rows.join('\n') + '\n');
        } catch (e) {
            console.error(`Worker ${this.workerIndex}: could not write tx log: ${e.message}`);
        }
    }
}

module.exports.createWorkloadModule = () => new SyntheaEHRWorkload();
