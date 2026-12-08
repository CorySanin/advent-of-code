import { promises as fsp } from 'fs';
import * as kiwi from '@lume/kiwi'

async function readInput(file?: string) {
    const p = file ?? process.argv[2];
    if (!p) {
        throw new Error('input file required');
    }
    const input = await fsp.readFile(p, { encoding: 'utf-8' });
    return input.trim().split('\n');
}

const solver = new kiwi.Solver();
const lines = await readInput();
const needle = process.argv[3] ?? 'X';

interface coords<T> {
    x: T,
    y: T
}

function getCoords(str: string): coords<number> {
    const parts = str.split(',').map(p => p.replace('+', ''));
    return {
        x: parseInt(parts[0]!),
        y: parseInt(parts[1]!)
    }
}

const vMap: Record<string, coords<kiwi.Variable>> = {};

function getVar(v: string) {
    if (v in vMap) {
        return vMap[v]!;
    }
    const kv = vMap[v] = {
        x: new kiwi.Variable(),
        y: new kiwi.Variable()
    };
    return kv
}

lines.forEach(l => {
    const tokens = l.split(' ');
    const v1str = tokens[0];
    const v1 = getVar(v1str!);
    if (tokens[2] == 'at') {
        const val = getCoords(tokens[3]!);
        solver.createConstraint(v1.x, kiwi.Operator.Eq, val.x);
        solver.createConstraint(v1.y, kiwi.Operator.Eq, val.y);
    }
    else if (tokens[2] == 'between') {
        const v2 = getVar(tokens[3]!);
        const v3 = getVar(tokens[5]!);
        solver.createConstraint(v2.x.plus(v3.x), kiwi.Operator.Eq, v1.x.multiply(2));
        solver.createConstraint(v2.y.plus(v3.y), kiwi.Operator.Eq, v1.y.multiply(2));
    }
    else {
        const diff = getCoords(tokens[2]!);
        const v2 = getVar(tokens[4]!);
        solver.createConstraint(v2.x.plus(diff.x), kiwi.Operator.Eq, v1.x);
        solver.createConstraint(v2.y.plus(diff.y), kiwi.Operator.Eq, v1.y);
    }
});

solver.updateVariables();

const result = getVar(needle);
console.log(`answer: ${result.x.value()},${result.y.value()}`);
