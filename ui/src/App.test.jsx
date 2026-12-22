import {render, screen} from '@testing-library/react';
import App from './App';

test('renders root path', () => {
  render(<App/>);
  expect(screen.getByRole('heading', {name: 'Capture Maps'})).toBeInTheDocument();
  expect(screen.getByRole('button', {name: 'Capture'})).toBeEnabled();
});
