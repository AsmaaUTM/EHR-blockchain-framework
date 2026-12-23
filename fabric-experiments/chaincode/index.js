'use strict';

const { Contract } = require('fabric-contract-api');

class EHRContract extends Contract {

    async InitLedger(ctx) {
        console.log('EHR Ledger initialized');
        return 'Ledger initialized';
    }

    async CreatePatientMetadata(ctx, patientId, storageId, provider, integrityHash, size, timestamp, encrypted, source) {
        const exists = await this.PatientExists(ctx, patientId);
        if (exists) {
            throw new Error('Patient ' + patientId + ' already exists');
        }
        // Use deterministic tx timestamp from Fabric (same on all peers)
        const txTimestamp = ctx.stub.getTxTimestamp();
        const createdAt = new Date(txTimestamp.seconds.low * 1000).toISOString();

        const metadata = {
            patientId,
            storageId,
            provider,
            integrityHash,
            size,
            timestamp,
            encrypted,
            source,
            docType: 'patientMetadata',
            createdAt: createdAt
        };
        await ctx.stub.putState(patientId, Buffer.from(JSON.stringify(metadata)));
        return JSON.stringify(metadata);
    }

    async GetPatientMetadata(ctx, patientId) {
        const data = await ctx.stub.getState(patientId);
        if (!data || data.length === 0) {
            throw new Error('Patient ' + patientId + ' does not exist');
        }
        return data.toString();
    }
    // ---- Full on-chain payload comparator (Configuration B) ----
    // Commits the complete clinical payload to the ledger, in contrast to
    // CreatePatientMetadata which commits only a fixed-size hash anchor.
    async CreatePatientFull(ctx, patientId, payload, timestamp, source) {
        const exists = await this.PatientExists(ctx, patientId);
        if (exists) {
            throw new Error('Patient ' + patientId + ' already exists');
        }
        const txTimestamp = ctx.stub.getTxTimestamp();
        const createdAt = new Date(txTimestamp.seconds.low * 1000).toISOString();

        const record = {
            patientId,
            payload,
            timestamp,
            source,
            docType: 'patientFull',
            createdAt: createdAt
        };
        await ctx.stub.putState(patientId, Buffer.from(JSON.stringify(record)));
        return JSON.stringify({ patientId, bytes: payload.length });
    }

    async GetPatientFull(ctx, patientId) {
        const data = await ctx.stub.getState(patientId);
        if (!data || data.length === 0) {
            throw new Error('Patient ' + patientId + ' does not exist');
        }
        return data.toString();
    }
    async PatientExists(ctx, patientId) {
        const data = await ctx.stub.getState(patientId);
        return data && data.length > 0;
    }

    async UpdatePatientMetadata(ctx, patientId, storageId, integrityHash) {
        const exists = await this.PatientExists(ctx, patientId);
        if (!exists) {
            throw new Error('Patient ' + patientId + ' does not exist');
        }
        const existing = JSON.parse((await ctx.stub.getState(patientId)).toString());
        existing.storageId = storageId;
        existing.integrityHash = integrityHash;
        const txTimestamp = ctx.stub.getTxTimestamp();
        existing.updatedAt = new Date(txTimestamp.seconds.low * 1000).toISOString();
        await ctx.stub.putState(patientId, Buffer.from(JSON.stringify(existing)));
        return JSON.stringify(existing);
    }

    async DeletePatientMetadata(ctx, patientId) {
        const exists = await this.PatientExists(ctx, patientId);
        if (!exists) {
            throw new Error('Patient ' + patientId + ' does not exist');
        }
        return ctx.stub.deleteState(patientId);
    }

    async GetAllPatients(ctx) {
        const allResults = [];
        const iterator = await ctx.stub.getStateByRange('', '');
        let result = await iterator.next();
        while (!result.done) {
            const strValue = Buffer.from(result.value.value.toString()).toString('utf8');
            let record;
            try { record = JSON.parse(strValue); }
            catch (err) { record = strValue; }
            allResults.push({ Key: result.value.key, Record: record });
            result = await iterator.next();
        }
        return JSON.stringify(allResults);
    }
}

module.exports = EHRContract;
