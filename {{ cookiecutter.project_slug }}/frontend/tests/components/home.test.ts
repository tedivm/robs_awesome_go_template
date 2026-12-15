import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import Page from '../../src/routes/+page.svelte';

describe('home page', () => {
	it('renders the project name', () => {
		render(Page);
		expect(screen.getByTestId('home-title')).toHaveTextContent('{{ cookiecutter.project_name }}');
	});
});
