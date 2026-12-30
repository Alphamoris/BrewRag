/*
 *  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
 *  Modified for BrewRag on 2026-12-30; see MODIFICATIONS.md.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen } from '@testing-library/react';
import { TooltipProvider } from '@/components/ui/tooltip';
import { HelpMenu } from './help-menu';

const mockFetch = jest.fn();
const mockOpen = jest.fn();
const mockFetchSystemVersion = jest.fn();

jest.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

jest.mock('@/ee/hooks/use-show-docs-entry', () => ({
  useShowDocsEntry: () => true,
}));

jest.mock('@/hooks/use-user-setting-request', () => ({
  useFetchSystemVersion: () => ({
    version: 'v0.15.1',
    fetchSystemVersion: mockFetchSystemVersion,
  }),
}));

jest.mock('@/components/icon-font', () => ({
  IconFontFill: ({ name }: { name: string }) => (
    <span aria-hidden="true">{name}</span>
  ),
}));

function renderHelpMenu() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  return render(
    <QueryClientProvider client={queryClient}>
      <TooltipProvider delayDuration={0}>
        <HelpMenu />
      </TooltipProvider>
    </QueryClientProvider>,
  );
}

function openHelpMenu() {
  fireEvent.keyDown(screen.getByRole('button', { name: 'header.help' }), {
    key: 'ArrowDown',
  });
}

describe('HelpMenu', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    Object.defineProperty(globalThis, 'fetch', {
      configurable: true,
      writable: true,
      value: mockFetch,
    });
    Object.defineProperty(window, 'open', {
      configurable: true,
      writable: true,
      value: mockOpen,
    });
    mockFetch.mockResolvedValue({
      ok: true,
      status: 200,
      json: jest.fn().mockResolvedValue({ stargazers_count: 97280 }),
    });
  });

  it('opens the local documentation and displays the local version', async () => {
    renderHelpMenu();
    expect(mockFetchSystemVersion).toHaveBeenCalledTimes(1);
    openHelpMenu();
    fireEvent.click(
      await screen.findByRole('menuitem', { name: 'sidebar.docs' }),
    );
    expect(mockOpen).toHaveBeenLastCalledWith(
      '/docs/',
      '_blank',
      'noreferrer,noopener',
    );
    openHelpMenu();
    expect(await screen.findByText('v0.15.1')).toBeInTheDocument();
    expect(screen.queryByText('header.github')).not.toBeInTheDocument();
    expect(screen.queryByText('header.discord')).not.toBeInTheDocument();
    expect(mockFetch).not.toHaveBeenCalled();
  });

  it('shows a BrewRag tooltip for Help instead of a native title', async () => {
    renderHelpMenu();

    const button = screen.getByRole('button', { name: 'header.help' });
    expect(button).not.toHaveAttribute('title');

    fireEvent.focus(button);

    expect(await screen.findByRole('tooltip')).toHaveTextContent('header.help');
  });
});
