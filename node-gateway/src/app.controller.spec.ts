import { AppController } from './app.controller';

describe('AppController', () => {
  it('GET /health retorna status ok', () => {
    expect(new AppController().health()).toEqual({ status: 'ok' });
  });
});
