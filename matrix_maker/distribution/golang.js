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
    children.forEach(c => {
        if (!c.isDirectory()) {
            return;
        }
        outputParams.push(`"${path.join(parent, c.name, `dec${c.name}.go`)}" "${path.join(parent, c.name, `dec${c.name}_test.go`)}"`);
    });
}
const outputValue = JSON.stringify({
    args: outputParams
});
console.log(`matrix=${outputValue}`);
//# sourceMappingURL=golang.js.map