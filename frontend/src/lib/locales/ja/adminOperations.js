export default {
  scmSettings: {
    setWorkspaceToken: 'ワークスペースのトークンを設定',
    replaceWorkspaceToken: 'ワークスペースのトークンを変更',
    workspaceTokenHelp: 'このワークスペースでは既定でプロバイダーのトークンを使用します。ここで個人アクセストークンを設定すると、この接続ではそちらが優先されます。',
    workspaceTokenSaved: 'ワークスペースのトークンを保存しました',
    workspaceTokenFailed: 'ワークスペースのトークンを保存できませんでした',
  },
  workspaceMembers: {
    roles: {
      viewer: {
        name: '閲覧者',
        description: 'ワークスペースの内容を閲覧し、ディスカッションに参加できます',
      },
      editor: {
        name: '編集者',
        description: 'このワークスペースでワークアイテムを作成・編集できます',
      },
      tester: {
        name: 'テスター',
        description: 'アイテムの閲覧、テストの実行、テストケースの管理、不具合の作成ができます',
      },
      administrator: {
        name: '管理者',
        description: 'アクセス権限を含め、ワークスペース全体を管理できます',
      },
    },
  },
};
