#!/usr/bin/env node
import { promises as fsp } from 'fs';
import path from 'path';
const args = process.argv;
if (args.length < 3) {
    console.error('input argument required');
    process.exit(1);
}
const dirNames = (args[2]?.split(',') || []).map(d => d.trim());
const outputParams = [];
for (let i = 0; i < dirNames.length; i++) {
    const parent = dirNames[i];
    const children = await fsp.readdir(parent, {
        withFileTypes: true
    });
    for (let i = 0; i < children.length; i++) {
        const c = children[i];
        const fname = path.join(parent, c.name, `dec${c.name}.go`);
        if (!c.isDirectory() || !(await fileExists(fname))) {
            continue;
        }
        outputParams.push(`"${fname}" "${path.join(parent, c.name, `dec${c.name}_test.go`)}"`);
    }
}
async function fileExists(f) {
    try {
        await fsp.stat(f);
        return true;
    }
    catch {
        return false;
    }
}
const outputValue = JSON.stringify({
    args: outputParams
});
console.log(`matrix=${outputValue}`);
//# sourceMappingURL=golang.js.map