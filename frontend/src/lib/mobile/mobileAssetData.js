import { assets } from '../api/assets.js';

/**
 * @param {number} assetId
 */
export function loadMobileAssetSummary(assetId) {
  return assets.get(assetId);
}
