import sharp from 'sharp';
import { fileURLToPath } from 'url';
import { dirname, join } from 'path';
import { readFileSync } from 'fs';

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);
const projectRoot = join(__dirname, '..');

const svgPath = join(projectRoot, 'frontend/src/assets/images/logo.svg');
const pngPath = join(projectRoot, 'build/appicon.png');

const svgBuffer = readFileSync(svgPath);

sharp(svgBuffer)
  .resize(1024, 1024, {
    fit: 'contain',
    background: { r: 0, g: 0, b: 0, alpha: 0 }
  })
  .png()
  .toFile(pngPath)
  .then(() => {
    console.log('✓ Successfully converted SVG to PNG:', pngPath);
  })
  .catch(err => {
    console.error('✗ Error converting SVG:', err.message);
    process.exit(1);
  });
