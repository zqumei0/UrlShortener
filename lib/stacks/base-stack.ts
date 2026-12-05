import { App, Stack, StackProps } from 'aws-cdk-lib';
import { Stage } from '../constants/base';

export interface BaseStackProps extends StackProps {
    readonly stage: Stage;
}

export class BaseStack extends Stack {
    readonly props: BaseStackProps;

    constructor(scope: App, id: string, props: BaseStackProps) {
        super(scope, id, props);
        this.props = props;
    }

    protected getRegion(): string {
        if (!this.props.env) {
        throw new Error('No environment provided.');
        }

        if (!this.props.env.region) {
        throw new Error('No region provided.');
        }

        return this.props.env.region;
    }

    protected getAccountId(): string {
        if (!this.props.env) {
        throw new Error('No environment provided.');
        }

        if (!this.props.env.account) {
        throw new Error('No account provided.');
        }

        return this.props.env.account;
    }

    protected createConstructId(name: string): string {
        return `${name}-${this.getRegion()}-${this.props.stage}`;
    }

    protected createConstructName(name: string): string {
        return `${name}${this.getRegion()}${this.props.stage}`;
    }

    protected isProd(): boolean {
        return this.props.stage === Stage.PROD;
    }
}