import { APP_PREFIX } from './const';
export { clsx as classNames } from 'clsx';
export const prefixClaName = (name: string, prefix = APP_PREFIX) => (name ? `${prefix}-${name}` : '');
export const getBEMElement = (block: string, element: string) => `${block}__${element}`;
export const getBEMModifier = (block: string, modifier: string) => `${block}--${modifier}`;
export const getFontInMac = () =>
    typeof navigator !== 'undefined' && /Mac/.test(navigator.platform) ? 'mac' : '';
